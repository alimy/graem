package model

type NotifyDefaultSave struct {
	Kind     string
	Settings NotifySettings
}

type NotifyDefaults struct {
	Users    NotifySettings
	Groups   NotifySettings
	Channels NotifySettings
}

func (d *NotifyDefaults) Get(kind string) NotifySettings {
	if d == nil {
		return NotifySettings{ShowPreviews: true, Sound: true}
	}
	switch kind {
	case "groups":
		return d.Groups
	case "channels":
		return d.Channels
	default:
		return d.Users
	}
}

func (d *NotifyDefaults) Set(kind string, settings NotifySettings) {
	if d == nil {
		return
	}
	switch kind {
	case "groups":
		d.Groups = settings
	case "channels":
		d.Channels = settings
	default:
		d.Users = settings
	}
}
