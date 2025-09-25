package firebase

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"

	"firebase.google.com/go/v4/messaging"
	fcm "github.com/appleboy/go-fcm"
	"github.com/bonjertech/bonjer-go-kit/pkg/config"
)

func ConnectFirebaseMessaging(cfg *config.Env) (*fcm.Client, error) {
	if cfg == nil {
		return nil, fmt.Errorf("firebase configuration cannot be nil")
	}

	if cfg.FirebaseMessagingKey == "" {
		return nil, fmt.Errorf("firebase messaging key path is required")
	}

	// Decode dari base64
	decodedFirebaseMessagingKey, err := base64.StdEncoding.DecodeString(cfg.FirebaseMessagingKey)
	if err != nil {
		return nil, fmt.Errorf("failed to decode base64: %w", err)
	}

	// Validasi apakah hasil decode adalah JSON valid
	var jsonData interface{}
	if err := json.Unmarshal(decodedFirebaseMessagingKey, &jsonData); err != nil {
		return nil, fmt.Errorf("decoded data is not valid JSON: %w", err)
	}

	// Marshal ulang untuk memastikan format []byte JSON
	jsonBytes, err := json.Marshal(jsonData)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal json: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	client, err := fcm.NewClient(
		ctx,
		fcm.WithCredentialsJSON(jsonBytes),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize FCM client: %w", err)
	}

	return client, nil
}

// MessagingSendSingle sends a message to a single device
func (pkg *Firebase) MessagingSendSingle(token string, data map[string]string) (int, int, error) {
	if token == "" {
		return 0, 0, fmt.Errorf("device token cannot be empty")
	}

	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	message := &messaging.Message{
		Token: token,
		Data:  data,
	}

	resp, err := pkg.FirebaseMessaging.Send(ctx, message)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to send message: %w", err)
	}

	return resp.SuccessCount, resp.FailureCount, nil
}

// SendMulticast sends a message to multiple devices (up to 500 tokens)
func (pkg *Firebase) SendMulticast(tokens []string, data map[string]string) (int, int, error) {
	if len(tokens) == 0 {
		return 0, 0, fmt.Errorf("tokens list cannot be empty")
	}
	if len(tokens) > 500 {
		return 0, 0, fmt.Errorf("cannot send to more than 500 tokens at once")
	}

	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	message := &messaging.MulticastMessage{
		Tokens: tokens,
		Data:   data,
	}

	resp, err := pkg.FirebaseMessaging.SendMulticast(ctx, message)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to send multicast message: %w", err)
	}

	return resp.SuccessCount, resp.FailureCount, nil
}

// MessagingSendTopic sends a message to a topic
func (pkg *Firebase) MessagingSendTopic(topic string, data map[string]string) (int, int, error) {
	if topic == "" {
		return 0, 0, fmt.Errorf("topic cannot be empty")
	}

	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	message := &messaging.Message{
		Topic: topic,
		Data:  data,
	}

	resp, err := pkg.FirebaseMessaging.Send(ctx, message)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to send topic message: %w", err)
	}

	return resp.SuccessCount, resp.FailureCount, nil
}

// SubscribeTopic subscribes devices to a topic
func (pkg *Firebase) SubscribeTopic(tokens []string, topic string) error {
	if len(tokens) == 0 {
		return fmt.Errorf("tokens list cannot be empty")
	}
	if topic == "" {
		return fmt.Errorf("topic cannot be empty")
	}
	if len(tokens) > 1000 {
		return fmt.Errorf("cannot subscribe more than 1000 tokens at once")
	}

	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	_, err := pkg.FirebaseMessaging.SubscribeTopic(ctx, tokens, topic)
	if err != nil {
		return fmt.Errorf("failed to subscribe to topic: %w", err)
	}

	return nil
}

// UnsubscribeTopic unsubscribes devices from a topic
func (pkg *Firebase) UnsubscribeTopic(tokens []string, topic string) error {
	if len(tokens) == 0 {
		return fmt.Errorf("tokens list cannot be empty")
	}
	if topic == "" {
		return fmt.Errorf("topic cannot be empty")
	}
	if len(tokens) > 1000 {
		return fmt.Errorf("cannot unsubscribe more than 1000 tokens at once")
	}

	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	_, err := pkg.FirebaseMessaging.UnsubscribeTopic(ctx, tokens, topic)
	if err != nil {
		return fmt.Errorf("failed to unsubscribe from topic: %w", err)
	}

	return nil
}
