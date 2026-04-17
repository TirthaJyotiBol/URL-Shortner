package events

type ClicksEvent struct {
	Alias    string `json:"alias"`
	Browser  string `json:"browser"`
	Device   string `json:"device"`
	DateTime string `json:"datetime"`
}