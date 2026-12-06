package event

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/eclipse-xfsc/credential-storage-service/internal/common"
	"github.com/eclipse-xfsc/credential-storage-service/internal/config"
	handlers "github.com/eclipse-xfsc/credential-storage-service/internal/handlers/common"
	"github.com/eclipse-xfsc/credential-storage-service/internal/model"
	"github.com/eclipse-xfsc/credential-storage-service/internal/services"
	messaging "github.com/eclipse-xfsc/nats-message-library"

	"github.com/cloudevents/sdk-go/v2/event"
	cloudeventprovider "github.com/eclipse-xfsc/cloud-event-provider"
	logPkg "github.com/eclipse-xfsc/microservice-core-go/pkg/logr"
	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwe"
	log "github.com/sirupsen/logrus"
)

type StorageMessaging struct {
	client *cloudeventprovider.CloudEventProviderClient
	logger *logPkg.Logger
}

var storagemessaging = new(StorageMessaging)

func StartCloudEvents() error {
	log.Info("start messaging!")

	if config.CurrentStorageConfig.Nats.StorageTopic == "" {
		return fmt.Errorf("nats storage topic is empty")
	}

	dur, err := time.ParseDuration(config.CurrentStorageConfig.Nats.TimeoutInSec)
	if err != nil {
		return err
	}

	client, err := cloudeventprovider.New(
		cloudeventprovider.Config{
			Protocol: cloudeventprovider.ProtocolTypeNats,
			Settings: cloudeventprovider.NatsConfig{
				Url:          config.CurrentStorageConfig.Nats.Url,
				QueueGroup:   config.CurrentStorageConfig.Nats.QueueGroup,
				TimeoutInSec: dur,
			},
		},
		cloudeventprovider.ConnectionTypeSub,
		config.CurrentStorageConfig.Nats.StorageTopic,
	)
	if err != nil {
		return err
	}

	storagemessaging.client = client

	go storagemessaging.listen()

	return nil
}

func (s *StorageMessaging) listen() {
	for {
		if err := s.client.SubCtx(context.Background(), handler); err != nil {
			log.Error(err, "error retrieving message")
		}
	}
}

func handler(event event.Event) {
	var newMessage messaging.StorageServiceStoreMessage
	err := json.Unmarshal(event.Data(), &newMessage)
	if err != nil {
		log.Errorf("error decoding storage message: %v", err)
		return
	}

	log.Debug("storage message received")

	getType(newMessage, common.GetEnvironment())
}

func getType(msg messaging.StorageServiceStoreMessage, env *common.Environment) {
	logger := env.GetLogger()

	authModel := model.AuthModel{
		Account:  msg.AccountId,
		TenantId: msg.TenantId,
		Region:   msg.Region,
		Country:  msg.Country,
	}

	presentation := false

	if msg.Type == messaging.StorePresentationType {
		presentation = true
	}

	if msg.ContentType == common.EncryptedContentType {
		message, err := jwe.Parse(msg.Payload)
		if err != nil {
			logger.Error(err, "body parse error")
			return
		}
		if message.ProtectedHeaders().Algorithm() != jwa.ECDH_ES_A256KW {
			logger.Error(nil, handlers.InvalidKeyEncryptionAlgorithm)
			return
		}
		if message.ProtectedHeaders().ContentEncryption() != jwa.ContentEncryptionAlgorithm(jwa.A256GCM) {
			logger.Error(nil, handlers.InvalidContentEncryptionAlgorithm)
			return
		}
		recipients := message.Recipients()
		if len(recipients) == 1 {
			if _, err := services.StoreMessage(context.Background(), msg.Id, msg.Payload, authModel, env, presentation, msg.HolderBinding); err != nil {
				logger.Error(err, "could not store message")
				return
			}
		}
	} else {
		/*var message map[string]interface{} // DO NOT PARSE, SD-JWT is just a string
		if err := json.Unmarshal(msg.Payload, &message); err != nil {
			logger.Error(err, "not a json body")
			return
		}*/
		if _, err := services.StoreMessage(context.Background(), msg.Id, msg.Payload, authModel, env, presentation, msg.HolderBinding); err != nil {
			logger.Error(err, "could not store message")
			return
		}
	}
}
