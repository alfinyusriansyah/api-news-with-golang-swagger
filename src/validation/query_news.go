package validation

type QueryNews struct {
	Page      int    `query:"page"`
	Limit     int    `query:"limit"`
	Category  string `query:"category"`
	Sentiment string `query:"sentiment"`
	DateFrom  string `query:"date_from"`
	DateTo    string `query:"date_to"`
	Search    string `query:"search"`
	MediaIDs  []int  `query:"media_id"`
	Export    bool   `query:"export"`
}
