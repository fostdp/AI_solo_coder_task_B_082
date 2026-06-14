package ancient_tech

import (
	"encoding/json"
	"math"
	"net/http"
	"sort"
	"strconv"

	"github.com/gorilla/mux"

	"grotto-monitor/backend/config"
	"grotto-monitor/backend/models"
	"grotto-monitor/backend/repository"
)

type AncientTechManager struct {
	repo   *repository.Repository
	params config.AncientTechParams
}

func NewAncientTechManager(repo *repository.Repository, params config.AncientTechParams) *AncientTechManager {
	return &AncientTechManager{
		repo:   repo,
		params: params,
	}
}

func (atm *AncientTechManager) RegisterRoutes(r *mux.Router) {
	r.Use(corsMiddleware)
	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/ancient-techs", atm.GetAncientTechs).Methods("GET", "OPTIONS")
	api.HandleFunc("/modern-techs", atm.GetModernTechs).Methods("GET", "OPTIONS")
	api.HandleFunc("/tech-comparison", atm.CompareTechs).Methods("POST", "OPTIONS")
	api.HandleFunc("/tech-map-markers", atm.GetTechMapMarkers).Methods("GET", "OPTIONS")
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

func (atm *AncientTechManager) GetAncientTechs(w http.ResponseWriter, r *http.Request) {
	techs, err := atm.repo.GetAllAncientTechs()
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, techs)
}

func (atm *AncientTechManager) GetModernTechs(w http.ResponseWriter, r *http.Request) {
	techs, err := atm.repo.GetAllModernTechs()
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, techs)
}

func (atm *AncientTechManager) GetTechMapMarkers(w http.ResponseWriter, r *http.Request) {
	markers, err := atm.repo.GetTechMapMarkers()
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, markers)
}

func (atm *AncientTechManager) evaluateAncientTechEffectiveness(tech models.AncientProtectionTech) float64 {
	longevityFactor := float64(tech.LongevityYears) / float64(atm.params.MaxLongevityYears)
	longevityFactor = math.Max(0.1, math.Min(1.0, longevityFactor))

	historicalValue := 0.5
	if len(tech.HistoricalRecords) > 50 {
		historicalValue = 0.8
	}
	if len(tech.SiteIDs) > 2 {
		historicalValue += 0.1
	}

	combinedScore := atm.params.EffectivenessWeightAncient*tech.EffectivenessScore +
		atm.params.DurabilityWeight*longevityFactor +
		(1.0 - atm.params.EffectivenessWeightAncient - atm.params.DurabilityWeight) * historicalValue

	return math.Round(combinedScore*1000) / 1000
}

func (atm *AncientTechManager) evaluateModernTechEffectiveness(tech models.ModernProtectionTech) float64 {
	effectiveness := tech.EffectivenessScore
	durabilityFactor := float64(tech.DurabilityYears) / 50.0
	durabilityFactor = math.Max(0.1, math.Min(1.0, durabilityFactor))
	costFactor := 1.0 - math.Min(1.0, tech.Cost/5000.0)

	combinedScore := atm.params.EffectivenessWeightModern*effectiveness +
		atm.params.DurabilityWeight*durabilityFactor +
		atm.params.CostWeight*costFactor

	return math.Round(combinedScore*1000) / 1000
}

func (atm *AncientTechManager) compareAncientModern(
	ancient models.AncientProtectionTech,
	modern models.ModernProtectionTech,
) models.TechComparison {
	ancientScore := atm.evaluateAncientTechEffectiveness(ancient)
	modernScore := atm.evaluateModernTechEffectiveness(modern)

	effectivenessRatio := ancient.EffectivenessScore / modern.EffectivenessScore
	durabilityRatio := float64(ancient.LongevityYears) / float64(modern.DurabilityYears)
	costRatio := modern.Cost / 1000.0

	overallScore := ancientScore / modernScore
	if overallScore > 1.5 {
		overallScore = 1.5
	}
	overallScore = math.Round(overallScore*1000) / 1000

	var recommendation string
	switch {
	case overallScore >= 1.2:
		recommendation = "古代技术在综合评估中表现更优，建议在修复中优先考虑传承和应用该古代技艺，可结合现代材料进行改进。"
	case overallScore >= 0.9:
		recommendation = "古代技术与现代技术效果相当，建议根据具体保护需求选择，可考虑两者结合使用以达到最佳效果。"
	case overallScore >= 0.7:
		recommendation = "现代技术在综合评估中略占优势，建议以现代技术为主，适当借鉴古代技术的理念和经验。"
	default:
		recommendation = "现代技术在综合评估中表现更优，建议采用现代保护技术，同时可参考古代技术的历史经验。"
	}

	return models.TechComparison{
		AncientTechID:     ancient.ID,
		AncientTechName:   ancient.ChineseName,
		ModernTechID:      modern.ID,
		ModernTechName:    modern.Name,
		EffectivenessRatio: math.Round(effectivenessRatio*1000) / 1000,
		DurabilityRatio:    math.Round(durabilityRatio*1000) / 1000,
		CostRatio:          math.Round(costRatio*1000) / 1000,
		OverallScore:       overallScore,
		Recommendation:     recommendation,
	}
}

func (atm *AncientTechManager) findMatchingModernTech(
	ancient models.AncientProtectionTech,
	modernTechs []models.ModernProtectionTech,
) *models.ModernProtectionTech {
	categoryMap := map[string]string{
		"表面装饰":   "表面封护",
		"表面封护":   "表面封护",
		"结构加固":   "结构加固",
		"颜料加固":   "颜料加固",
		"防水封护":   "表面封护",
		"层间粘接":   "颜料加固",
		"颜料处理":   "颜料加固",
		"环境调控":   "环境调控",
	}

	targetCategory := categoryMap[ancient.Category]
	if targetCategory == "" {
		targetCategory = ancient.Category
	}

	var bestMatch *models.ModernProtectionTech
	bestScore := -1.0

	for i := range modernTechs {
		mt := modernTechs[i]
		if mt.Category == targetCategory || targetCategory == "" {
			score := atm.evaluateModernTechEffectiveness(mt)
			if score > bestScore {
				bestScore = score
				bestMatch = &mt
			}
		}
	}

	if bestMatch == nil && len(modernTechs) > 0 {
		bestMatch = &modernTechs[0]
	}

	return bestMatch
}

func (atm *AncientTechManager) CompareTechs(w http.ResponseWriter, r *http.Request) {
	var req models.TechComparisonRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		req = models.TechComparisonRequest{SiteID: 0}
	}

	ancientTechs, err := atm.repo.GetAllAncientTechs()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to load ancient techs")
		return
	}

	modernTechs, err := atm.repo.GetAllModernTechs()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to load modern techs")
		return
	}

	markers, _ := atm.repo.GetTechMapMarkers()

	if req.SiteID > 0 {
		var filteredAncient []models.AncientProtectionTech
		for _, at := range ancientTechs {
			for _, sid := range at.SiteIDs {
				if sid == req.SiteID {
					filteredAncient = append(filteredAncient, at)
					break
				}
			}
		}
		if len(filteredAncient) > 0 {
			ancientTechs = filteredAncient
		}
	}

	var comparisons []models.TechComparison
	for _, at := range ancientTechs {
		modern := atm.findMatchingModernTech(at, modernTechs)
		if modern != nil {
			comparison := atm.compareAncientModern(at, *modern)
			comparisons = append(comparisons, comparison)
		}
	}

	sort.Slice(comparisons, func(i, j int) bool {
		return comparisons[i].OverallScore > comparisons[j].OverallScore
	})

	response := models.TechComparisonResponse{
		AncientTechs: ancientTechs,
		ModernTechs:  modernTechs,
		Comparisons:  comparisons,
		MapMarkers:   markers,
	}

	respondJSON(w, http.StatusOK, response)
}

func parseSiteIDs(siteIDsStr string) []int {
	var ids []int
	if siteIDsStr == "" {
		return ids
	}
	var id int
	parts := splitTrim(siteIDsStr, ",")
	for _, p := range parts {
		if _, err := strconv.Atoi(p); err == nil {
			id, _ = strconv.Atoi(p)
			ids = append(ids, id)
		}
	}
	return ids
}

func splitTrim(s, sep string) []string {
	var result []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == sep[0] {
			part := trimSpace(s[start:i])
			if part != "" {
				result = append(result, part)
			}
			start = i + 1
		}
	}
	part := trimSpace(s[start:])
	if part != "" {
		result = append(result, part)
	}
	return result
}

func trimSpace(s string) string {
	start := 0
	end := len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t' || s[start] == '\n' || s[start] == '{') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t' || s[end-1] == '\n' || s[end-1] == '}') {
		end--
	}
	return s[start:end]
}
