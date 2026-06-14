package scheduling

import (
	"encoding/json"
	"math"
	"math/rand"
	"net/http"
	"sort"
	"strconv"

	"github.com/gorilla/mux"

	"grotto-monitor/backend/config"
	"grotto-monitor/backend/models"
	"grotto-monitor/backend/repository"
)

type SchedulingOptimizer struct {
	repo   *repository.Repository
	params config.SchedulingParams
}

func NewSchedulingOptimizer(repo *repository.Repository, params config.SchedulingParams) *SchedulingOptimizer {
	return &SchedulingOptimizer{
		repo:   repo,
		params: params,
	}
}

func (so *SchedulingOptimizer) RegisterRoutes(r *mux.Router) {
	r.Use(corsMiddleware)
	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/restoration-teams", so.GetRestorationTeams).Methods("GET", "OPTIONS")
	api.HandleFunc("/site-priorities", so.GetSitePriorities).Methods("GET", "OPTIONS")
	api.HandleFunc("/protection-resources", so.GetProtectionResources).Methods("GET", "OPTIONS")
	api.HandleFunc("/optimize-scheduling", so.OptimizeScheduling).Methods("POST", "OPTIONS")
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

func (so *SchedulingOptimizer) GetRestorationTeams(w http.ResponseWriter, r *http.Request) {
	teams, err := so.repo.GetAllRestorationTeams()
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, teams)
}

func (so *SchedulingOptimizer) GetSitePriorities(w http.ResponseWriter, r *http.Request) {
	priorities, err := so.repo.GetSitePriorities()
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, priorities)
}

func (so *SchedulingOptimizer) GetProtectionResources(w http.ResponseWriter, r *http.Request) {
	resources, err := so.repo.GetAllResources()
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, resources)
}

func (so *SchedulingOptimizer) calculateSiteScore(
	weatheringRate, priorityScore float64,
	requiredDays int,
	costPerDay float64,
) float64 {
	weatheringScore := weatheringRate / 3.0
	priorityScoreNorm := priorityScore
	daysScore := 1.0 - float64(requiredDays)/float64(so.params.MaxWorkDaysPerSite)
	costScore := 1.0 - math.Min(1.0, costPerDay/10000.0)

	totalScore := so.params.WeatheringRateWeight*weatheringScore +
		so.params.PriorityWeight*priorityScoreNorm +
		so.params.CostWeight*(daysScore*0.5+costScore*0.5)

	return totalScore
}

func (so *SchedulingOptimizer) estimateWorkDays(weatheringRate, priorityScore float64) int {
	baseDays := float64(so.params.MinWorkDaysPerSite)
	days := baseDays + weatheringRate*10 + priorityScore*15
	return int(math.Max(float64(so.params.MinWorkDaysPerSite), math.Min(float64(so.params.MaxWorkDaysPerSite), days)))
}

func (so *SchedulingOptimizer) estimateCost(team models.RestorationTeam, days int) float64 {
	skillMultiplier := 1.0 + (team.SkillLevel-0.5)*so.params.SkillLevelCostMultiplier
	return team.CostPerDay * float64(days) * skillMultiplier
}

type teamAvailability struct {
	teamID     int
	nextFreeDay int
}

type siteSchedule struct {
	siteID     int
	teamID     int
	startDay   int
	endDay     int
	duration   int
	cost       float64
	objectScore float64
}

func (so *SchedulingOptimizer) solveIntegerProgramming(
	sites []models.SiteSchedulingInfo,
	teams []models.RestorationTeam,
	timeHorizon int,
	maxBudget float64,
	prioritizeSites []int,
) ([]siteSchedule, float64, float64, int) {
	prioritizeMap := make(map[int]bool)
	for _, sid := range prioritizeSites {
		prioritizeMap[sid] = true
	}

	sort.Slice(sites, func(i, j int) bool {
		scoreI := so.calculateSiteScore(sites[i].WeatheringRate, sites[i].PriorityScore, sites[i].RequiredWorkDays, 0)
		scoreJ := so.calculateSiteScore(sites[j].WeatheringRate, sites[j].PriorityScore, sites[j].RequiredWorkDays, 0)
		if prioritizeMap[sites[i].SiteID] && !prioritizeMap[sites[j].SiteID] {
			return true
		}
		if !prioritizeMap[sites[i].SiteID] && prioritizeMap[sites[j].SiteID] {
			return false
		}
		return scoreI > scoreJ
	})

	teamAvail := make([]teamAvailability, len(teams))
	for i, t := range teams {
		teamAvail[i] = teamAvailability{teamID: t.ID, nextFreeDay: 0}
	}

	var schedules []siteSchedule
	totalCost := 0.0
	totalWorkDays := 0
	totalObjective := 0.0

	for _, site := range sites {
		bestTeamIdx := -1
		bestStartDay := -1
		bestObjective := -1.0

		for ti, team := range teams {
			requiredDays := site.RequiredWorkDays
			startDay := teamAvail[ti].nextFreeDay
			endDay := startDay + requiredDays - 1

			if endDay >= timeHorizon {
				continue
			}

			estimatedCost := so.estimateCost(team, requiredDays)
			if totalCost+estimatedCost > maxBudget && maxBudget > 0 {
				continue
			}

			teamMatch := 1.0
			if site.WeatheringRate > 1.5 && (team.Specialization == "结构加固" || team.Specialization == "石刻加固") {
				teamMatch = 1.2
			}
			if site.PriorityScore > 0.8 && (team.Specialization == "壁画修复" || team.Specialization == "彩绘修复") {
				teamMatch = 1.2
			}

			objective := site.PriorityScore * teamMatch * (1.0 - float64(startDay)/float64(timeHorizon))
			objective -= estimatedCost / maxBudget

			if objective > bestObjective {
				bestObjective = objective
				bestTeamIdx = ti
				bestStartDay = startDay
			}
		}

		if bestTeamIdx >= 0 {
			team := teams[bestTeamIdx]
			requiredDays := site.RequiredWorkDays
			endDay := bestStartDay + requiredDays - 1
			estimatedCost := so.estimateCost(team, requiredDays)

			schedules = append(schedules, siteSchedule{
				siteID:     site.SiteID,
				teamID:     team.ID,
				startDay:   bestStartDay,
				endDay:     endDay,
				duration:   requiredDays,
				cost:       estimatedCost,
				objectScore: site.PriorityScore,
			})

			teamAvail[bestTeamIdx].nextFreeDay = endDay + 1
			totalCost += estimatedCost
			totalWorkDays += requiredDays
			totalObjective += site.PriorityScore
		}
	}

	return schedules, totalObjective, totalCost, totalWorkDays
}

func (so *SchedulingOptimizer) optimizeWithLocalSearch(
	sites []models.SiteSchedulingInfo,
	teams []models.RestorationTeam,
	timeHorizon int,
	maxBudget float64,
	prioritizeSites []int,
) ([]siteSchedule, float64, float64, int) {
	bestSchedules, bestObjective, bestCost, bestWorkDays := so.solveIntegerProgramming(
		sites, teams, timeHorizon, maxBudget, prioritizeSites,
	)

	for iter := 0; iter < so.params.MaxIterations; iter++ {
		neighborSites := make([]models.SiteSchedulingInfo, len(sites))
		copy(neighborSites, sites)

		if len(neighborSites) >= 2 {
			i := rand.Intn(len(neighborSites))
			j := rand.Intn(len(neighborSites))
			neighborSites[i], neighborSites[j] = neighborSites[j], neighborSites[i]
		}

		schedules, objective, cost, workDays := so.solveIntegerProgramming(
			neighborSites, teams, timeHorizon, maxBudget, prioritizeSites,
		)

		if objective > bestObjective {
			bestSchedules = schedules
			bestObjective = objective
			bestCost = cost
			bestWorkDays = workDays
		}
	}

	return bestSchedules, bestObjective, bestCost, bestWorkDays
}

func (so *SchedulingOptimizer) OptimizeScheduling(w http.ResponseWriter, r *http.Request) {
	var req models.SchedulingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		req = models.SchedulingRequest{
			TimeHorizonDays: so.params.TimeHorizonDefault,
			MaxBudget:       0,
		}
	}

	if req.TimeHorizonDays <= 0 {
		req.TimeHorizonDays = so.params.TimeHorizonDefault
	}

	sites, err := so.repo.GetAllSites()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to load sites")
		return
	}

	teams, err := so.repo.GetAllRestorationTeams()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to load teams")
		return
	}

	priorities, err := so.repo.GetSitePriorities()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to load priorities")
		return
	}

	priorityMap := make(map[int]models.SitePriority)
	for _, p := range priorities {
		priorityMap[p.SiteID] = p
	}

	var siteInfos []models.SiteSchedulingInfo
	for _, site := range sites {
		weatheringRate, _ := so.repo.GetAverageWeatheringRate(int64(site.ID))

		priority, hasPriority := priorityMap[site.ID]
		priorityScore := 0.5
		urgencyLevel := "中"
		if hasPriority {
			priorityScore = priority.PriorityScore
			urgencyLevel = priority.UrgencyLevel
		}

		requiredDays := so.estimateWorkDays(weatheringRate, priorityScore)
		estimatedCost := float64(requiredDays) * so.params.BaseCostPerDayPerPerson * 5.0

		siteInfos = append(siteInfos, models.SiteSchedulingInfo{
			SiteID:          site.ID,
			SiteName:        site.Name,
			WeatheringRate:  math.Round(weatheringRate*10000) / 10000,
			PriorityScore:   math.Round(priorityScore*1000) / 1000,
			UrgencyLevel:    urgencyLevel,
			RequiredWorkDays: requiredDays,
			EstimatedCost:   math.Round(estimatedCost*100) / 100,
		})
	}

	schedules, objectiveValue, totalCost, totalWorkDays := so.optimizeWithLocalSearch(
		siteInfos, teams, req.TimeHorizonDays, req.MaxBudget, req.PrioritizeSites,
	)

	teamMap := make(map[int]models.RestorationTeam)
	for _, t := range teams {
		teamMap[t.ID] = t
	}

	siteMap := make(map[int]models.GrottoSite)
	for _, s := range sites {
		siteMap[s.ID] = s
	}

	var assignments []models.ScheduleAssignment
	var ganttData []models.GanttTask

	for i, s := range schedules {
		team := teamMap[s.teamID]
		site := siteMap[s.siteID]

		assignments = append(assignments, models.ScheduleAssignment{
			TeamID:   team.ID,
			TeamName: team.Name,
			SiteID:   site.ID,
			SiteName: site.Name,
			StartDay: s.startDay,
			EndDay:   s.endDay,
			Duration: s.duration,
			Cost:     math.Round(s.cost*100) / 100,
		})

		ganttData = append(ganttData, models.GanttTask{
			ID:        "task-" + strconv.Itoa(i),
			TaskName:  site.Name + " 修复",
			SiteName:  site.Name,
			TeamName:  team.Name,
			StartDay:  s.startDay,
			EndDay:    s.endDay,
			Progress:  0,
			Priority:  math.Round(s.objectScore*1000) / 1000,
		})
	}

	resourceUsage := make(map[string]float64)
	teamUsage := make(map[int]int)
	for _, s := range schedules {
		teamUsage[s.teamID] += s.duration
	}
	for _, t := range teams {
		usagePercent := float64(teamUsage[t.ID]) / float64(req.TimeHorizonDays) * 100
		resourceUsage[t.Name] = math.Round(usagePercent*10) / 10
	}

	var recommendation string
	coveredSites := len(schedules)
	totalSites := len(siteInfos)

	switch {
	case coveredSites == totalSites:
		recommendation = "所有石窟都已纳入保护调度计划。建议按此方案执行，重点关注高优先级石窟的修复质量和进度，定期评估保护效果并动态调整调度方案。"
	case coveredSites >= totalSites*2/3:
		recommendation = "大部分石窟已纳入保护计划。建议优先确保已调度石窟的修复质量，同时考虑增加预算或延长时间跨度以覆盖剩余石窟。可适当调整团队配置提高效率。"
	case coveredSites > 0:
		recommendation = "仅部分石窟纳入保护计划。建议优先处理紧急度高的石窟，考虑增加修复团队或延长时间跨度，同时优化资源配置提高保护效率。"
	default:
		recommendation = "当前条件下无法安排有效保护计划。建议重新评估时间跨度、预算限制或团队资源配置，确保至少高优先级石窟能得到及时保护。"
	}

	response := models.SchedulingResponse{
		ObjectiveValue:  math.Round(objectiveValue*1000) / 1000,
		TotalCost:       math.Round(totalCost*100) / 100,
		TotalWorkDays:   totalWorkDays,
		SiteInfos:       siteInfos,
		Assignments:     assignments,
		GanttData:       ganttData,
		ResourceUsage:   resourceUsage,
		Recommendation:  recommendation,
	}

	respondJSON(w, http.StatusOK, response)
}
