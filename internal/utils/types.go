package utils

type Features struct {
	IsDemoUser              bool `json:"is_demo_user"`
	HasCustomResolution     bool `json:"has_custom_resolution"`
	HasQuickPlaysSupport    bool `json:"has_quick_plays_support"`
	IsQuickPlaySingleplayer bool `json:"is_quick_play_singleplayer"`
	IsQuickPlayMultiplayer  bool `json:"is_quick_play_multiplayer"`
	IsQuickPlayRealms       bool `json:"is_quick_play_realms"`
}

// default rule struct can be used for arguments and libraries too
type Rule struct {
	Action string `json:"action"`
	Os     struct {
		Name string `json:"name"`
		Arch string `json:"arch"`
	} `json:"os"`
	Features *Features `json:"features,omitempty"` // Found only in arguments
}

// default artifact struct, just holds the following file information
type Artifact struct {
	Path string `json:"path,omitempty"` // this field is found only for libraries and assets
	Sha1 string `json:"sha1"`
	Size int    `json:"size"`
	URL  string `json:"url"`
}
