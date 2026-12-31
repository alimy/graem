package tg

import (
	"testing"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func TestParseStoryAreas(t *testing.T) {
	raw := []tg.MediaAreaClass{
		&tg.MediaAreaURL{Coordinates: tg.MediaAreaCoordinates{X: 50, Y: 75, W: 40, H: 10}, URL: "https://example.com"},
		&tg.MediaAreaWeather{Coordinates: tg.MediaAreaCoordinates{X: 50, Y: 65, W: 25, H: 8}, Emoji: "☀️", TemperatureC: 23},
		&tg.MediaAreaGeoPoint{Coordinates: tg.MediaAreaCoordinates{X: 50, Y: 80, W: 40, H: 10}, Geo: &tg.GeoPoint{Lat: 12.3, Long: 45.6}},
		&tg.MediaAreaSuggestedReaction{Coordinates: tg.MediaAreaCoordinates{X: 80, Y: 85, W: 16, H: 8}, Reaction: &tg.ReactionEmoji{Emoticon: "🔥"}},
	}
	areas := parseStoryAreas(raw)
	if len(areas) != 4 || areas[0].Kind != "url" || areas[0].URL != "https://example.com" ||
		areas[1].Kind != "weather" || areas[1].Emoji != "☀️" || areas[1].Temperature != 23 ||
		areas[2].Kind != "location" || areas[2].Lat != 12.3 || areas[2].Lon != 45.6 ||
		areas[3].Kind != "reaction" || areas[3].Emoji != "🔥" {
		t.Fatalf("story areas = %+v", areas)
	}
	out := storyMediaAreas([]model.StoryArea{
		{Kind: "url", X: 50, Y: 70, W: 40, H: 10, URL: "https://example.com"},
		{Kind: "weather", X: 50, Y: 60, W: 20, H: 8, Emoji: "☀️", Temperature: 18},
		{Kind: "location", X: 50, Y: 80, W: 40, H: 10, Lat: 1, Lon: 2},
		{Kind: "reaction", X: 80, Y: 85, W: 16, H: 8, Emoji: "🔥"},
	})
	if len(out) != 4 {
		t.Fatalf("serialized story areas = %d", len(out))
	}
	if _, ok := out[0].(*tg.MediaAreaURL); !ok {
		t.Fatal("url area not serialized")
	}
	if _, ok := out[1].(*tg.MediaAreaWeather); !ok {
		t.Fatal("weather area not serialized")
	}
	if _, ok := out[2].(*tg.MediaAreaGeoPoint); !ok {
		t.Fatal("location area not serialized")
	}
	if _, ok := out[3].(*tg.MediaAreaSuggestedReaction); !ok {
		t.Fatal("reaction area not serialized")
	}
}
