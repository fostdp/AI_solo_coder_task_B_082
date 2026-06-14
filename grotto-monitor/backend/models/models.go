package models

import "time"

type GrottoSite struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Location    string    `json:"location"`
	RockType    string    `json:"rock_type"`
	CreatedAt   time.Time `json:"created_at"`
	Description string    `json:"description"`
	Latitude    float64   `json:"latitude"`
	Longitude   float64   `json:"longitude"`
}

type Sensor struct {
	ID            int       `json:"id"`
	SiteID        int       `json:"site_id"`
	SensorCode    string    `json:"sensor_code"`
	SensorType    string    `json:"sensor_type"`
	Type          string    `json:"type"`
	PositionX     float64   `json:"position_x"`
	PositionY     float64   `json:"position_y"`
	PositionZ     float64   `json:"position_z"`
	InstalledAt   time.Time `json:"installed_at"`
	Status        string    `json:"status"`
	BaselineValue float64   `json:"baseline_value"`
}

type MonitoringData struct {
	Time     time.Time `json:"time"`
	SensorID int       `json:"sensor_id"`
	SiteID   int       `json:"site_id"`
	Value    float64   `json:"value"`
}

type MonitoringDataInput struct {
	Time     time.Time `json:"time"`
	SensorID int       `json:"sensor_id"`
	SiteID   int       `json:"site_id"`
	Value    float64   `json:"value"`
}

type MonitoringDataInsert struct {
	Time     time.Time `json:"time"`
	SensorID int       `json:"sensor_id"`
	SiteID   int       `json:"site_id"`
	Value    float64   `json:"value"`
}

type ProtectionMaterial struct {
	ID                   int     `json:"id"`
	Name                 string  `json:"name"`
	Category             string  `json:"category"`
	PenetrationDepth     float64 `json:"penetration_depth"`
	Breathability        float64 `json:"breathability"`
	WeatheringResistance float64 `json:"weathering_resistance"`
	Compatibility        float64 `json:"compatibility"`
	Cost                 float64 `json:"cost"`
	DurabilityYears      float64 `json:"durability_years"`
	Description          string  `json:"description"`
}

type Alert struct {
	ID           int       `json:"id"`
	SiteID       int       `json:"site_id"`
	SensorID     int       `json:"sensor_id"`
	AlertType    string    `json:"alert_type"`
	Severity     string    `json:"severity"`
	Message      string    `json:"message"`
	Value        float64   `json:"value"`
	Threshold    float64   `json:"threshold"`
	TriggeredAt  time.Time `json:"triggered_at"`
	Acknowledged bool      `json:"acknowledged"`
}

type AlertFilter struct {
	SiteID       *int  `json:"site_id"`
	Acknowledged *bool `json:"acknowledged"`
}

type MonitoringHourly struct {
	Bucket   time.Time `json:"bucket"`
	SensorID int       `json:"sensor_id"`
	SiteID   int       `json:"site_id"`
	AvgValue float64   `json:"avg_value"`
	MinValue float64   `json:"min_value"`
	MaxValue float64   `json:"max_value"`
}

type WeatheringPredictionRequest struct {
	SiteID      int     `json:"site_id"`
	Temperature float64 `json:"temperature"`
	Humidity    float64 `json:"humidity"`
}

type PredictionRequest struct {
	SiteID      int     `json:"site_id"`
	Temperature float64 `json:"temperature"`
	Humidity    float64 `json:"humidity"`
}

type WeatheringPredictionResponse struct {
	PredictedRate  float64 `json:"predicted_rate"`
	RiskLevel      string  `json:"risk_level"`
	Recommendation string  `json:"recommendation"`
	Confidence     float64 `json:"confidence"`
}

type PredictionResult struct {
	PredictedRate  float64 `json:"predicted_rate"`
	RiskLevel      string  `json:"risk_level"`
	Recommendation string  `json:"recommendation"`
	Confidence     float64 `json:"confidence"`
}

type BatchPredictionRequest struct {
	SiteID       int                          `json:"site_id"`
	Combinations []WeatheringPredictionRequest `json:"combinations"`
}

type BatchPredictionResponse struct {
	Predictions []WeatheringPredictionResponse `json:"predictions"`
}

type TOPSISRequest struct {
	SiteID     int                `json:"site_id"`
	RockType   string             `json:"rock_type"`
	Priorities map[string]float64 `json:"priorities"`
}

type TOPSISResult struct {
	MaterialID   int     `json:"material_id"`
	MaterialName string  `json:"material_name"`
	TOPSISScore  float64 `json:"topsis_score"`
	Rank         int     `json:"rank"`
}

type TOPSISResponse struct {
	Results             []TOPSISResult             `json:"results"`
	DecisionMatrix      [][]float64                `json:"decision_matrix"`
	NormalizedMatrix    [][]float64                `json:"normalized_matrix"`
	WeightedMatrix      [][]float64                `json:"weighted_matrix"`
	MissingInfo         []map[string]interface{}   `json:"missing_info,omitempty"`
	SensitivityAnalysis []SensitivityAnalysisResult `json:"sensitivity_analysis,omitempty"`
	StabilityScore      float64                    `json:"stability_score"`
}

type WeatheringRatePoint struct {
	Time         time.Time `json:"time"`
	Rate         float64   `json:"rate"`
	Temperature  float64   `json:"temperature"`
	Humidity     float64   `json:"humidity"`
}

type GrottoFeatureVector struct {
	Latitude        float64
	Longitude       float64
	RockTypeOneHot  []float64
	ClimateZone     float64
	Elevation       float64
	AnnualAvgTemp   float64
	AnnualAvgHum    float64
	AridityIndex    float64
	TemperatureVar  float64
	HumidityVar     float64
}

type SensitivityAnalysisResult struct {
	AttributeName   string  `json:"attribute_name"`
	OriginalWeight  float64 `json:"original_weight"`
	PerturbedWeight float64 `json:"perturbed_weight"`
	ScoreChange     float64 `json:"score_change"`
	RankChange      int     `json:"rank_change"`
	Sensitivity     float64 `json:"sensitivity"`
}

type Pigment struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	ChineseName string    `json:"chinese_name"`
	ColorCode   string    `json:"color_code"`
	Type        string    `json:"type"`
	CreatedAt   time.Time `json:"created_at"`
	Description string    `json:"description"`
}

type PigmentSpectrum struct {
	ID            int       `json:"id"`
	PigmentID     int       `json:"pigment_id"`
	Wavelength    float64   `json:"wavelength"`
	AbsorptionCoeff float64 `json:"absorption_coeff"`
	ScatteringCoeff float64 `json:"scattering_coeff"`
	Reflectance   float64   `json:"reflectance"`
	CreatedAt     time.Time `json:"created_at"`
}

type PigmentFadingRequest struct {
	SiteID          int       `json:"site_id"`
	PigmentIDs      []int     `json:"pigment_ids"`
	Temperature     float64   `json:"temperature"`
	Humidity        float64   `json:"humidity"`
	LightIntensity  float64   `json:"light_intensity"`
	DurationHours   float64   `json:"duration_hours"`
	LayerThickness  float64   `json:"layer_thickness"`
}

type PigmentFadingState struct {
	PigmentID     int       `json:"pigment_id"`
	PigmentName   string    `json:"pigment_name"`
	OriginalColor string    `json:"original_color"`
	FadedColor    string    `json:"faded_color"`
	FadingDegree  float64   `json:"fading_degree"`
	Reflectance   []float64 `json:"reflectance"`
	CIELAB        []float64 `json:"cielab"`
	ColorDelta    float64   `json:"color_delta"`
}

type PigmentFadingResponse struct {
	States     []PigmentFadingState `json:"states"`
	Timeline   []float64            `json:"timeline"`
	FadingCurves [][]float64        `json:"fading_curves"`
	KubelkaMunkParams map[string]interface{} `json:"kubelka_munk_params"`
}

type CO2SensorData struct {
	Time     time.Time `json:"time"`
	SiteID   int       `json:"site_id"`
	SensorID int       `json:"sensor_id"`
	CO2Level float64   `json:"co2_level"`
}

type CarryingCapacityRequest struct {
	SiteID            int     `json:"site_id"`
	CaveVolume        float64 `json:"cave_volume"`
	VentilationRate   float64 `json:"ventilation_rate"`
	OutdoorCO2        float64 `json:"outdoor_co2"`
	CO2EmissionRate   float64 `json:"co2_emission_rate"`
	CO2Threshold      float64 `json:"co2_threshold"`
	StayDurationMin   float64 `json:"stay_duration_min"`
	CurrentVisitors   int     `json:"current_visitors"`
}

type CarryingCapacityResponse struct {
	MaxInstantCapacity int     `json:"max_instant_capacity"`
	MaxDailyCapacity   int     `json:"max_daily_capacity"`
	RecommendedLimit   int     `json:"recommended_limit"`
	CO2Threshold       float64 `json:"co2_threshold"`
	CurrentCO2Level    float64 `json:"current_co2_level"`
	TimeToThreshold    float64 `json:"time_to_threshold_minutes"`
	CO2TimeSeries      []float64 `json:"co2_time_series"`
	TimeLabels         []string  `json:"time_labels"`
	Recommendation     string  `json:"recommendation"`
	WarningLevel       string  `json:"warning_level"`
}

type AncientProtectionTech struct {
	ID                int       `json:"id"`
	Name              string    `json:"name"`
	ChineseName       string    `json:"chinese_name"`
	Dynasty           string    `json:"dynasty"`
	Category          string    `json:"category"`
	Materials         string    `json:"materials"`
	Procedure         string    `json:"procedure"`
	HistoricalRecords string    `json:"historical_records"`
	CreatedAt         time.Time `json:"created_at"`
	LongevityYears    int       `json:"longevity_years"`
	EffectivenessScore float64  `json:"effectiveness_score"`
	SiteIDs           []int     `json:"site_ids"`
}

type ModernProtectionTech struct {
	ID                int       `json:"id"`
	Name              string    `json:"name"`
	Category          string    `json:"category"`
	Materials         string    `json:"materials"`
	EffectivenessScore float64  `json:"effectiveness_score"`
	DurabilityYears   int       `json:"durability_years"`
	Cost              float64   `json:"cost"`
}

type TechComparisonRequest struct {
	SiteID int `json:"site_id"`
}

type TechComparisonResponse struct {
	AncientTechs  []AncientProtectionTech `json:"ancient_techs"`
	ModernTechs   []ModernProtectionTech  `json:"modern_techs"`
	Comparisons   []TechComparison        `json:"comparisons"`
	MapMarkers    []MapMarker             `json:"map_markers"`
}

type TechComparison struct {
	AncientTechID  int     `json:"ancient_tech_id"`
	AncientTechName string `json:"ancient_tech_name"`
	ModernTechID   int     `json:"modern_tech_id"`
	ModernTechName string  `json:"modern_tech_name"`
	EffectivenessRatio float64 `json:"effectiveness_ratio"`
	DurabilityRatio float64 `json:"durability_ratio"`
	CostRatio       float64 `json:"cost_ratio"`
	OverallScore    float64 `json:"overall_score"`
	Recommendation  string  `json:"recommendation"`
}

type MapMarker struct {
	SiteID      int       `json:"site_id"`
	SiteName    string    `json:"site_name"`
	Latitude    float64   `json:"latitude"`
	Longitude   float64   `json:"longitude"`
	TechIDs     []int     `json:"tech_ids"`
	TechNames   []string  `json:"tech_names"`
	Description string    `json:"description"`
}

type ProtectionResource struct {
	ID         int     `json:"id"`
	Type       string  `json:"type"`
	Name       string  `json:"name"`
	Capacity   int     `json:"capacity"`
	CostPerDay float64 `json:"cost_per_day"`
	Available  bool    `json:"available"`
}

type RestorationTeam struct {
	ID              int     `json:"id"`
	Name            string  `json:"name"`
	Specialization  string  `json:"specialization"`
	Size            int     `json:"size"`
	SkillLevel      float64 `json:"skill_level"`
	CostPerDay      float64 `json:"cost_per_day"`
	CurrentSiteID   *int    `json:"current_site_id"`
	AvailableFrom   string  `json:"available_from"`
}

type SchedulingRequest struct {
	TimeHorizonDays int `json:"time_horizon_days"`
	MaxBudget       float64 `json:"max_budget"`
	PrioritizeSites []int `json:"prioritize_sites"`
}

type SiteSchedulingInfo struct {
	SiteID          int     `json:"site_id"`
	SiteName        string  `json:"site_name"`
	WeatheringRate  float64 `json:"weathering_rate"`
	PriorityScore   float64 `json:"priority_score"`
	UrgencyLevel    string  `json:"urgency_level"`
	RequiredWorkDays int    `json:"required_work_days"`
	EstimatedCost   float64 `json:"estimated_cost"`
}

type ScheduleAssignment struct {
	TeamID      int     `json:"team_id"`
	TeamName    string  `json:"team_name"`
	SiteID      int     `json:"site_id"`
	SiteName    string  `json:"site_name"`
	StartDay    int     `json:"start_day"`
	EndDay      int     `json:"end_day"`
	Duration    int     `json:"duration"`
	Cost        float64 `json:"cost"`
}

type SchedulingResponse struct {
	ObjectiveValue  float64              `json:"objective_value"`
	TotalCost       float64              `json:"total_cost"`
	TotalWorkDays   int                  `json:"total_work_days"`
	SiteInfos       []SiteSchedulingInfo `json:"site_infos"`
	Assignments     []ScheduleAssignment `json:"assignments"`
	GanttData       []GanttTask          `json:"gantt_data"`
	ResourceUsage   map[string]float64   `json:"resource_usage"`
	Recommendation  string               `json:"recommendation"`
}

type GanttTask struct {
	ID        string `json:"id"`
	TaskName  string `json:"task_name"`
	SiteName  string `json:"site_name"`
	TeamName  string `json:"team_name"`
	StartDay  int    `json:"start_day"`
	EndDay    int    `json:"end_day"`
	Progress  float64 `json:"progress"`
	Priority  float64 `json:"priority"`
}

type CaveEnvironment struct {
	ID             int       `json:"id"`
	SiteID         int       `json:"site_id"`
	CaveName       string    `json:"cave_name"`
	Volume         float64   `json:"volume"`
	VentilationRate float64  `json:"ventilation_rate"`
	EntranceArea   float64   `json:"entrance_area"`
	MaxCapacityEst int       `json:"max_capacity_est"`
	CreatedAt      time.Time `json:"created_at"`
}

type SitePriority struct {
	ID                int       `json:"id"`
	SiteID            int       `json:"site_id"`
	PriorityScore     float64   `json:"priority_score"`
	UrgencyLevel      string    `json:"urgency_level"`
	LastAssessmentDate time.Time `json:"last_assessment_date"`
	AssessmentNotes   string    `json:"assessment_notes"`
	CreatedAt         time.Time `json:"created_at"`
}
