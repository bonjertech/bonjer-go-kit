package firebase

import (
	"context"

	"firebase.google.com/go/v4/messaging"
	"github.com/appleboy/go-fcm"
	"github.com/bonjertech/bonjer-gokit/pkg/config"
)

func ConnectFirebaseMessaging(cfg *config.Env) (fcmClient *fcm.Client, err error) {
	ctx := context.TODO()
	fcmClient, err = fcm.NewClient(
		ctx,
		fcm.WithCredentialsFile(cfg.FirebaseMessagingKeyPath),
	)
	if err != nil {
		return
	}

	return
}

func (pkg *Firebase) MessagingSendSingle(token string, data map[string]string) (successCount int, failureCount int, err error) {
	ctx := context.TODO()

	message := &messaging.Message{
		Token: token,
		Data:  data,
	}

	resp, err := pkg.FcmClient.Send(
		ctx,
		message,
	)
	if err != nil {
		return
	}

	successCount = resp.SuccessCount
	failureCount = resp.FailureCount
	return
}

func (pkg *Firebase) MessagingSendTopic(topic string, data map[string]string) (successCount int, failureCount int, err error) {
	ctx := context.TODO()

	resp, err := pkg.FcmClient.Send(
		ctx,
		&messaging.Message{
			Topic: topic,
			Data:  data,
		},
	)
	if err != nil {
		return
	}

	successCount = resp.SuccessCount
	failureCount = resp.FailureCount
	return
}
