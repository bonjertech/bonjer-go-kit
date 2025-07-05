package firebase

import (
	"github.com/appleboy/go-fcm"
	"github.com/bonjertech/bonjer-gokit/pkg/config"
)

type Firebase struct {
	config    *config.Env
	FcmClient *fcm.Client
}

func NewFirebase(cfg *config.Env, fcmClient *fcm.Client) *Firebase {
	return &Firebase{
		config:    cfg,
		FcmClient: fcmClient,
	}
}
