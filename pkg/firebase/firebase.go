package firebase

import (
	"time"

	fcm "github.com/appleboy/go-fcm"
	"github.com/bonjertech/bonjer-go-kit/pkg/config"
)

const (
	defaultTimeout = 10 * time.Second
)

type Firebase struct {
	config            *config.Env
	FirebaseMessaging *fcm.Client
}

func NewFirebase(cfg *config.Env, firebaseMessaging *fcm.Client) *Firebase {
	return &Firebase{
		config:            cfg,
		FirebaseMessaging: firebaseMessaging,
	}
}
