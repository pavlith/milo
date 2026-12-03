//go:build android

package mobile

import (
	"encoding/json"
	"errors"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Native is the Android-only Workbench facade for status snapshots.
type Native struct{}

type NetworkStatus struct {
	Connected bool   `json:"connected"`
	Transport string `json:"type"`
}

func (*Native) SetStatusBarDarkIcons(darkIcons bool) {
	if darkIcons {
		application.Mobile.SetStatusBar(`{"style":"dark"}`)
	} else {
		application.Mobile.SetStatusBar(`{"style":"light"}`)
	}
}

func (*Native) Network() (NetworkStatus, error) {
	var result NetworkStatus
	if err := json.Unmarshal([]byte(application.Android.NetworkJSON()), &result); err != nil {
		return result, errors.New("Android network status is unavailable")
	}
	if result.Connected && result.Transport == "none" {
		result.Transport = "unknown"
	}
	return result, nil
}
