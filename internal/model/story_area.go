package model

type StoryArea struct {
	Kind        string
	X, Y, W, H  float64
	Rotation    float64
	Radius      float64
	URL         string
	Emoji       string
	DocumentID  int64
	Temperature float64
	Title       string
	Address     string
	Lat         float64
	Lon         float64
}

func (a StoryArea) IsZero() bool {
	return a.Kind == "" && a.URL == "" && a.Title == "" && a.Emoji == ""
}
