package main

// CommonConfig represents the common configuration in the request
type CommonConfig struct {
	UserID            string `json:"userid"`
	LocationID        string `json:"locationid"`
	StartsOn          string `json:"startson"`
	EndsOn            string `json:"endson"`
	LocationType      string `json:"locationtype"`
	RequestTimestamp  string `json:"requesttimestamp"`
	SearchID          string `json:"searchid"`
	RoomConfiguration string `json:"roomconfiguration"`
}

// OfferConfig represents the offers configuration in the request
type OfferConfig struct {
	ClusterID []int     `json:"clusterid"`
	Score     []float64 `json:"score"`
}

// PersonalizeRequestModel represents the complete request structure
type PersonalizeRequestModel struct {
	Common CommonConfig `json:"common"`
	Offers OfferConfig  `json:"offers"`
}

// PersonalizeResponseModel represents the response structure
type PersonalizeResponseModel struct {
	FinalRank        []int  `json:"final_rank"`
	LtrRank          []int  `json:"ltr_rank"`
	PersoRank        *[]int `json:"perso_rank,omitempty"`
	HistoryAvailable bool   `json:"history_available"`
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status string `json:"status"`
}

// UserStatusResponse represents the user status response
type UserStatusResponse struct {
	HistoryAvailable bool `json:"history_available"`
}

// ValidationError represents validation error details
type ValidationError struct {
	Loc  []interface{} `json:"loc"`
	Msg  string        `json:"msg"`
	Type string        `json:"type"`
}

// HTTPValidationError represents the validation error response
type HTTPValidationError struct {
	Detail []ValidationError `json:"detail"`
}
