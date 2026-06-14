package carrying_capacity

import (
	"encoding/json"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"

	"grotto-monitor/backend/config"
	"grotto-monitor/backend/models"
	"grotto-monitor/backend/repository"
)

type CarryingCapacityAssessor struct {
	repo   *repository.Repository
	params config.CarryingCapacityParams
}

func NewCarryingCapacityAssessor(repo *repository.Repository, params config.CarryingCapacityParams) *CarryingCapacityAssessor {
	return &CarryingCapacityAssessor{
		repo:   repo,
		params: params,
	}
}

func (cca *CarryingCapacityAssessor) RegisterRoutes(r *mux.Router) {
	r.Use(corsMiddleware)
	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/sites/{id}/carrying-capacity", cca.AssessCarryingCapacity).Methods("POST", "OPTIONS")
	api.HandleFunc("/sites/{id}/cave-environment", cca.GetCaveEnvironment).Methods("GET", "OPTIONS")
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func (cca *CarryingCapacityAssessor) GetCaveEnvironment(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid site id")
		return
	}

	env, err := cca.repo.GetCaveEnvironment(int64(id))
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if env == nil {
		site, _ := cca.repo.GetSiteByID(int64(id))
		env = &models.CaveEnvironment{
			SiteID:         id,
			CaveName:       site.Name + " 主洞窟",
			Volume:         cca.params.DefaultCaveVolume,
			VentilationRate: cca.params.DefaultVentilationRate,
			EntranceArea:   10.0,
			MaxCapacityEst: 30,
		}
	}
	respondJSON(w, http.StatusOK, env)
}

func (cca *CarryingCapacityAssessor) simulateCO2Diffusion(
	initialCO2, outdoorCO2, emissionRate, ventilationRate, volume float64,
	numVisitors int, stayDurationMin, timeStepMin, maxMinutes float64,
) ([]float64, float64) {
	numSteps := int(math.Ceil(maxMinutes / timeStepMin))
	co2Levels := make([]float64, numSteps)
	co2Levels[0] = initialCO2

	dt := timeStepMin / 60.0
	Q := ventilationRate * volume
	totalEmission := emissionRate * float64(numVisitors)

	var timeToThreshold float64 = -1

	for i := 1; i < numSteps; i++ {
		currentCO2 := co2Levels[i-1]

		accumulation := totalEmission * dt
		exchange := Q * (outdoorCO2 - currentCO2) * dt / volume
		diffusion := cca.params.CO2DiffusionCoeff * (outdoorCO2 - currentCO2) * dt / math.Sqrt(volume)

		newCO2 := currentCO2 + accumulation + exchange + diffusion

		decayTime := stayDurationMin / 60.0
		if float64(i)*timeStepMin > stayDurationMin {
			decayFactor := math.Exp(-(float64(i)*timeStepMin - stayDurationMin) / (decayTime * 60.0))
			newCO2 = outdoorCO2 + (currentCO2-outdoorCO2)*decayFactor + totalEmission*dt*decayFactor
		}

		co2Levels[i] = math.Max(outdoorCO2, math.Min(5000, newCO2))

		if timeToThreshold < 0 && co2Levels[i] >= cca.params.DefaultCO2Threshold {
			timeToThreshold = float64(i) * timeStepMin
		}
	}

	return co2Levels, timeToThreshold
}

func (cca *CarryingCapacityAssessor) findMaxCapacity(
	initialCO2, outdoorCO2, emissionRate, ventilationRate, volume float64,
	stayDurationMin, timeStepMin, maxMinutes, co2Threshold float64,
) int {
	low := 0
	high := 200
	maxCapacity := 0

	for low <= high {
		mid := (low + high) / 2
		if mid == 0 {
			maxCapacity = mid
			low = mid + 1
			continue
		}

		co2Levels, _ := cca.simulateCO2Diffusion(
			initialCO2, outdoorCO2, emissionRate, ventilationRate, volume,
			mid, stayDurationMin, timeStepMin, maxMinutes,
		)

		exceeds := false
		for _, co2 := range co2Levels {
			if co2 > co2Threshold {
				exceeds = true
				break
			}
		}

		if !exceeds {
			maxCapacity = mid
			low = mid + 1
		} else {
			high = mid - 1
		}
	}

	return maxCapacity
}

func (cca *CarryingCapacityAssessor) AssessCarryingCapacity(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]
	siteID, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid site id")
		return
	}

	var req models.CarryingCapacityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		req = models.CarryingCapacityRequest{
			SiteID:          siteID,
			CaveVolume:      cca.params.DefaultCaveVolume,
			VentilationRate: cca.params.DefaultVentilationRate,
			OutdoorCO2:      cca.params.DefaultOutdoorCO2,
			CO2EmissionRate: cca.params.DefaultCO2EmissionRate,
			CO2Threshold:    cca.params.DefaultCO2Threshold,
			StayDurationMin: cca.params.DefaultStayDurationMin,
			CurrentVisitors: 0,
		}
	}

	env, _ := cca.repo.GetCaveEnvironment(int64(siteID))
	if env != nil {
		if req.CaveVolume == 0 {
			req.CaveVolume = env.Volume
		}
		if req.VentilationRate == 0 {
			req.VentilationRate = env.VentilationRate
		}
		if env.MaxCapacityEst > 0 && req.CO2Threshold == 0 {
			req.CO2Threshold = cca.params.DefaultCO2Threshold
		}
	}

	if req.CaveVolume == 0 {
		req.CaveVolume = cca.params.DefaultCaveVolume
	}
	if req.VentilationRate == 0 {
		req.VentilationRate = cca.params.DefaultVentilationRate
	}
	if req.OutdoorCO2 == 0 {
		req.OutdoorCO2 = cca.params.DefaultOutdoorCO2
	}
	if req.CO2EmissionRate == 0 {
		req.CO2EmissionRate = cca.params.DefaultCO2EmissionRate
	}
	if req.CO2Threshold == 0 {
		req.CO2Threshold = cca.params.DefaultCO2Threshold
	}
	if req.StayDurationMin == 0 {
		req.StayDurationMin = cca.params.DefaultStayDurationMin
	}

	currentCO2, _ := cca.repo.GetCurrentCO2Level(int64(siteID))
	if currentCO2 < req.OutdoorCO2 {
		currentCO2 = req.OutdoorCO2
	}

	maxMinutes := float64(cca.params.MaxSimulationMinutes)
	timeStepMin := float64(cca.params.TimeStepMinutes)

	maxInstantCapacity := cca.findMaxCapacity(
		currentCO2, req.OutdoorCO2, req.CO2EmissionRate,
		req.VentilationRate, req.CaveVolume,
		req.StayDurationMin, timeStepMin, maxMinutes, req.CO2Threshold,
	)

	co2Levels, timeToThreshold := cca.simulateCO2Diffusion(
		currentCO2, req.OutdoorCO2, req.CO2EmissionRate,
		req.VentilationRate, req.CaveVolume,
		req.CurrentVisitors, req.StayDurationMin, timeStepMin, maxMinutes,
	)

	turnoverRate := 60.0 / req.StayDurationMin
	maxDailyCapacity := int(float64(maxInstantCapacity) * turnoverRate * 8)

	var recommendedLimit int
	if req.CurrentVisitors > 0 {
		recommendedLimit = int(float64(maxInstantCapacity) * 0.8)
	} else {
		recommendedLimit = int(float64(maxInstantCapacity) * 0.9)
	}

	timeLabels := make([]string, len(co2Levels))
	for i := range co2Levels {
		t := time.Now().Add(time.Duration(float64(i)*timeStepMin) * time.Minute)
		timeLabels[i] = t.Format("15:04")
	}

	var warningLevel string
	if currentCO2 >= cca.params.DangerThreshold {
		warningLevel = "危险"
	} else if currentCO2 >= cca.params.WarningThreshold {
		warningLevel = "警告"
	} else {
		warningLevel = "正常"
	}

	var recommendation string
	switch warningLevel {
	case "危险":
		recommendation = "当前CO2浓度已超过危险阈值！请立即启动应急方案：1. 停止游客进入；2. 开启强制通风系统；3. 引导已进入游客有序撤离；4. 密切监测CO2浓度变化，待恢复正常后评估影响。"
	case "警告":
		recommendation = "当前CO2浓度接近阈值，建议：1. 减少50%游客流量；2. 加强通风换气；3. 缩短游客停留时间至" + strconv.Itoa(int(req.StayDurationMin*0.7)) + "分钟以内；4. 增加监测频率。"
	default:
		if req.CurrentVisitors > recommendedLimit {
			recommendation = "当前游客数量接近承载上限，建议限流至" + strconv.Itoa(recommendedLimit) + "人以内，确保文物安全和游客体验。可通过分时段预约、延长开放时间等方式平衡保护与利用。"
		} else {
			recommendation = "当前环境条件良好，游客承载量充足。建议维持现有游客管理措施，持续监测CO2浓度和温湿度变化，预防突发情况。"
		}
	}

	response := models.CarryingCapacityResponse{
		MaxInstantCapacity: maxInstantCapacity,
		MaxDailyCapacity:   maxDailyCapacity,
		RecommendedLimit:   recommendedLimit,
		CO2Threshold:       req.CO2Threshold,
		CurrentCO2Level:    math.Round(currentCO2*100) / 100,
		TimeToThreshold:    timeToThreshold,
		CO2TimeSeries:      co2Levels,
		TimeLabels:         timeLabels,
		Recommendation:     recommendation,
		WarningLevel:       warningLevel,
	}

	respondJSON(w, http.StatusOK, response)
}
