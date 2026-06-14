package pigment_fading

import (
	"encoding/json"
	"math"
	"net/http"
	"strconv"
	"sync"

	"github.com/gorilla/mux"

	"grotto-monitor/backend/config"
	"grotto-monitor/backend/models"
	"grotto-monitor/backend/repository"
)

type PigmentFadingSimulator struct {
	repo       *repository.Repository
	params     config.PigmentFadingParams
	spectraCache map[int][]models.PigmentSpectrum
	cacheMu    sync.RWMutex
}

func NewPigmentFadingSimulator(repo *repository.Repository, params config.PigmentFadingParams) *PigmentFadingSimulator {
	return &PigmentFadingSimulator{
		repo:         repo,
		params:       params,
		spectraCache: make(map[int][]models.PigmentSpectrum),
	}
}

func (pfs *PigmentFadingSimulator) RegisterRoutes(r *mux.Router) {
	r.Use(corsMiddleware)
	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/pigments", pfs.GetPigments).Methods("GET", "OPTIONS")
	api.HandleFunc("/pigments/{id}/spectrum", pfs.GetPigmentSpectrum).Methods("GET", "OPTIONS")
	api.HandleFunc("/pigment-fading/simulate", pfs.SimulateFading).Methods("POST", "OPTIONS")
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

func (pfs *PigmentFadingSimulator) GetPigments(w http.ResponseWriter, r *http.Request) {
	pigments, err := pfs.repo.GetAllPigments()
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, pigments)
}

func (pfs *PigmentFadingSimulator) GetPigmentSpectrum(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid pigment id")
		return
	}

	spectra, err := pfs.repo.GetPigmentSpectra(int64(id))
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, spectra)
}

func (pfs *PigmentFadingSimulator) kubelkaMunkReflectance(K, S, d float64) float64 {
	if S < 1e-8 {
		return 0
	}
	K_S := K / S
	a := 0.5 * (K_S + 1)
	b := math.Sqrt(a*a - 1)
	sinh_bd := math.Sinh(b * S * d)
	cosh_bd := math.Cosh(b * S * d)
	if math.Abs(b*S*d) < 1e-6 {
		R_inf := a - b
		return 1 - (K_S * d)
	}
	R_inf := a - b
	numerator := 1 - R_inf*math.Exp(-2*b*S*d)
	denominator := 1 - R_inf*R_inf*math.Exp(-2*b*S*d)
	return R_inf * numerator / denominator
}

func (pfs *PigmentFadingSimulator) getOrLoadSpectra(pigmentID int) ([]models.PigmentSpectrum, error) {
	pfs.cacheMu.RLock()
	if cached, ok := pfs.spectraCache[pigmentID]; ok {
		pfs.cacheMu.RUnlock()
		return cached, nil
	}
	pfs.cacheMu.RUnlock()

	spectra, err := pfs.repo.GetPigmentSpectra(int64(pigmentID))
	if err != nil {
		return nil, err
	}

	pfs.cacheMu.Lock()
	pfs.spectraCache[pigmentID] = spectra
	pfs.cacheMu.Unlock()

	return spectra, nil
}

func (pfs *PigmentFadingSimulator) computeFadingRate(
	originalK, originalS float64,
	temperature, humidity, lightIntensity float64,
) (float64, float64) {
	lightFactor := 1.0 + pfs.params.LightSensitivityBase*lightIntensity/1000.0
	humidityFactor := 1.0 + pfs.params.HumiditySensitivityBase*(humidity/100.0)*(humidity/100.0)
	tempFactor := 1.0 + pfs.params.TempSensitivityBase*(temperature-20.0)

	fadingRate := lightFactor * humidityFactor * tempFactor

	newK := originalK * (1.0 + 0.01*fadingRate)
	newS := originalS * (1.0 - 0.005*fadingRate)

	return newK, newS
}

func (pfs *PigmentFadingSimulator) spectrumToRGB(spectra []models.PigmentSpectrum, wavelengths []float64) string {
	var R, G, B float64
	for i, s := range spectra {
		wl := wavelengths[i]
		reflect := s.Reflectance

		xBar := cieColorMatchingX(wl)
		yBar := cieColorMatchingY(wl)
		zBar := cieColorMatchingZ(wl)

		R += reflect * xBar
		G += reflect * yBar
		B += reflect * zBar
	}

	maxVal := math.Max(R, math.Max(G, B))
	if maxVal > 0 {
		R /= maxVal
		G /= maxVal
		B /= maxVal
	}

	rInt := int(math.Round(math.Max(0, math.Min(255, R*255))))
	gInt := int(math.Round(math.Max(0, math.Min(255, G*255))))
	bInt := int(math.Round(math.Max(0, math.Min(255, B*255))))

	return "#" + strconv.FormatInt(int64(rInt), 16) +
		strconv.FormatInt(int64(gInt), 16) +
		strconv.FormatInt(int64(bInt), 16)
}

func cieColorMatchingX(wl float64) float64 {
	if wl >= 380 && wl < 440 {
		return 0.0013*math.Exp(-0.03*(440-wl)) - 0.00004*math.Exp(-0.06*(440-wl))
	} else if wl >= 440 && wl < 490 {
		return 0.01*math.Exp(-0.045*(wl-440))
	} else if wl >= 490 && wl < 560 {
		return 0.004*math.Exp(-0.02*(wl-500)) + 0.008*math.Exp(-0.015*(560-wl))
	} else if wl >= 560 && wl < 640 {
		return 0.02*math.Exp(-0.012*(wl-560))
	} else if wl >= 640 && wl <= 780 {
		return 0.006*math.Exp(-0.015*(wl-640))
	}
	return 0
}

func cieColorMatchingY(wl float64) float64 {
	if wl >= 380 && wl < 500 {
		return 0.002*math.Exp(-0.03*(500-wl))
	} else if wl >= 500 && wl < 600 {
		return 0.015*math.Exp(-0.01*math.Pow(wl-555, 2)/100)
	} else if wl >= 600 && wl <= 780 {
		return 0.008*math.Exp(-0.015*(wl-600))
	}
	return 0
}

func cieColorMatchingZ(wl float64) float64 {
	if wl >= 380 && wl < 450 {
		return 0.008*math.Exp(-0.025*(450-wl))
	} else if wl >= 450 && wl < 520 {
		return 0.005*math.Exp(-0.02*(wl-450))
	}
	return 0
}

func (pfs *PigmentFadingSimulator) spectraToCIELAB(spectra []models.PigmentSpectrum, wavelengths []float64) []float64 {
	var X, Y, Z float64
	for i, s := range spectra {
		wl := wavelengths[i]
		reflect := s.Reflectance

		X += reflect * cieColorMatchingX(wl)
		Y += reflect * cieColorMatchingY(wl)
		Z += reflect * cieColorMatchingZ(wl)
	}

	Xn := 95.047
	Yn := 100.000
	Zn := 108.883

	xr := X / Xn
	yr := Y / Yn
	zr := Z / Zn

	fx := labF(xr)
	fy := labF(yr)
	fz := labF(zr)

	L := 116.0*fy - 16.0
	a := 500.0 * (fx - fy)
	b := 200.0 * (fy - fz)

	return []float64{L, a, b}
}

func labF(t float64) float64 {
	if t > math.Pow(6.0/29.0, 3) {
		return math.Cbrt(t)
	}
	return t/(3*math.Pow(6.0/29.0, 2)) + 4.0/29.0
}

func colorDeltaE(lab1, lab2 []float64) float64 {
	dL := lab2[0] - lab1[0]
	da := lab2[1] - lab1[1]
	db := lab2[2] - lab1[2]
	return math.Sqrt(dL*dL + da*da + db*db)
}

func (pfs *PigmentFadingSimulator) SimulateFading(w http.ResponseWriter, r *http.Request) {
	var req models.PigmentFadingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	pigments, err := pfs.repo.GetAllPigments()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to load pigments")
		return
	}

	pigmentMap := make(map[int]models.Pigment)
	for _, p := range pigments {
		pigmentMap[p.ID] = p
	}

	timeSteps := pfs.params.SimulationTimeSteps
	timeline := make([]float64, timeSteps)
	for i := 0; i < timeSteps; i++ {
		timeline[i] = float64(i) * req.DurationHours / float64(timeSteps)
	}

	states := make([]models.PigmentFadingState, 0, len(req.PigmentIDs))
	fadingCurves := make([][]float64, 0, len(req.PigmentIDs))
	wavelengths := make([]float64, 0)

	for _, pid := range req.PigmentIDs {
		spectra, err := pfs.getOrLoadSpectra(pid)
		if err != nil {
			continue
		}
		if len(wavelengths) == 0 {
			for _, s := range spectra {
				wavelengths = append(wavelengths, s.Wavelength)
			}
		}

		pigment := pigmentMap[pid]

		originalSpectra := make([]models.PigmentSpectrum, len(spectra))
		copy(originalSpectra, spectra)

		originalLab := pfs.spectraToCIELAB(originalSpectra, wavelengths)
		originalColor := pfs.spectrumToRGB(originalSpectra, wavelengths)

		currentSpectra := make([]models.PigmentSpectrum, len(spectra))
		copy(currentSpectra, spectra)

		fadingCurve := make([]float64, timeSteps)
		fadingCurve[0] = 0

		for step := 1; step < timeSteps; step++ {
			dt := req.DurationHours / float64(timeSteps)

			for i := range currentSpectra {
				K := currentSpectra[i].AbsorptionCoeff
				S := currentSpectra[i].ScatteringCoeff

				newK, newS := pfs.computeFadingRate(K, S, req.Temperature, req.Humidity, req.LightIntensity)
				currentSpectra[i].AbsorptionCoeff = newK
				currentSpectra[i].ScatteringCoeff = newS

				newReflect := pfs.kubelkaMunkReflectance(newK, newS, req.LayerThickness)
				currentSpectra[i].Reflectance = newReflect
			}

			newLab := pfs.spectraToCIELAB(currentSpectra, wavelengths)
			deltaE := colorDeltaE(originalLab, newLab)
			fadingCurve[step] = math.Min(100, deltaE)
		}

		fadedColor := pfs.spectrumToRGB(currentSpectra, wavelengths)
		fadedLab := pfs.spectraToCIELAB(currentSpectra, wavelengths)
		finalDeltaE := colorDeltaE(originalLab, fadedLab)

		reflectance := make([]float64, len(currentSpectra))
		for i, s := range currentSpectra {
			reflectance[i] = s.Reflectance
		}

		states = append(states, models.PigmentFadingState{
			PigmentID:     pid,
			PigmentName:   pigment.ChineseName,
			OriginalColor: originalColor,
			FadedColor:    fadedColor,
			FadingDegree:  math.Min(100, finalDeltaE),
			Reflectance:   reflectance,
			CIELAB:        fadedLab,
			ColorDelta:    finalDeltaE,
		})
		fadingCurves = append(fadingCurves, fadingCurve)
	}

	kmParams := map[string]interface{}{
		"K0":                pfs.params.KubelkaMunkK0,
		"S0":                pfs.params.KubelkaMunkS0,
		"layer_thickness":   req.LayerThickness,
		"temperature":       req.Temperature,
		"humidity":          req.Humidity,
		"light_intensity":   req.LightIntensity,
		"light_sensitivity": pfs.params.LightSensitivityBase,
		"humidity_sensitivity": pfs.params.HumiditySensitivityBase,
		"temp_sensitivity": pfs.params.TempSensitivityBase,
	}

	response := models.PigmentFadingResponse{
		States:          states,
		Timeline:        timeline,
		FadingCurves:    fadingCurves,
		KubelkaMunkParams: kmParams,
	}

	respondJSON(w, http.StatusOK, response)
}
