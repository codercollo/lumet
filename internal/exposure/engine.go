package exposure

import "math"

type Method string

const (
	MethodManualCount   Method = "manual_count"
	MethodTrafficSensor Method = "traffic_sensor"
	MethodCorridorProxy Method = "corridor_proxy"
	MethodOSMFallback   Method = "osm_fallback"
)

type Input struct {
	StructureID     int64
	DailyVolume     int
	VisibilityRatio float64
	FacingFactor    float64
	Method          Method
}

type Estimate struct {
	StructureID        int64   `json:"structure_id"`
	Method             Method  `json:"method"`
	DailyImpressions   int     `json:"daily_impressions"`
	WeeklyImpressions  int     `json:"weekly_impressions"`
	MonthlyImpressions int     `json:"monthly_impressions"`
	ConfidenceScore    float64 `json:"confidence_score"`
}

func Compute(in Input) (Estimate, error) {
	if err := ValidateDailyVolume(in.DailyVolume); err != nil {
		return Estimate{}, err
	}

	vis := in.VisibilityRatio
	if vis <= 0 {
		vis = 0.35
	}
	if vis > 1 {
		vis = 1
	}

	facing := in.FacingFactor
	if facing <= 0 {
		facing = 0.85
	}

	daily := int(math.Round(float64(in.DailyVolume) * vis * facing))
	weekly := daily * 7
	monthly := daily * 30

	baseConf := 0.45
	switch in.Method {
	case MethodManualCount:
		baseConf = 0.90
	case MethodTrafficSensor:
		baseConf = 0.95
	case MethodCorridorProxy:
		baseConf = 0.70
	case MethodOSMFallback:
		baseConf = 0.45
	}

	conf, err := ClampConfidence(baseConf)
	if err != nil {
		return Estimate{}, err
	}

	return Estimate{
		StructureID:        in.StructureID,
		Method:             in.Method,
		DailyImpressions:   daily,
		WeeklyImpressions:  weekly,
		MonthlyImpressions: monthly,
		ConfidenceScore:    conf,
	}, nil
}
