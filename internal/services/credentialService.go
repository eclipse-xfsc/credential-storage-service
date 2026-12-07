package services

import (
	"context"
	b64 "encoding/base64"
	"encoding/json"
	"errors"
	"fmt"

	messaging "github.com/eclipse-xfsc/nats-message-library"

	"github.com/eclipse-xfsc/credential-storage-service/internal/common"
	"github.com/eclipse-xfsc/credential-storage-service/internal/connection"
	"github.com/eclipse-xfsc/credential-storage-service/internal/crypto"
	handlers "github.com/eclipse-xfsc/credential-storage-service/internal/handlers/common"
	"github.com/eclipse-xfsc/credential-storage-service/internal/model"

	"github.com/sirupsen/logrus"
)

func StoreMessage(ctx context.Context,
	id string,
	msg []byte,
	authModel model.AuthModel, env *common.Environment, presentation bool, bindings ...*messaging.HolderBinding) (*model.Receipt, error) {
	var binding *messaging.HolderBinding
	if len(bindings) > 1 {
		return nil, errors.New("multiple holder bindings for one credential")
	}
	if len(bindings) > 0 {
		binding = bindings[0]
	}
	if binding != nil && (presentation || binding.Namespace == "" || binding.Group == "" || binding.KeyId == "") {
		return nil, errors.New("invalid holder binding")
	}

	session := env.GetSession()

	if env.GetContentType() == common.EncryptedContentType {
		cipher, err := crypto.EncryptMessage(authModel.Account, env.GetCryptoNamespace(), env.GetCryptoGroup(), msg, ctx, env.GetCryptoProvider())
		if err == nil && cipher != nil {

			receipt := handlers.CreateTransactionReciept(ctx, authModel, env)

			if receipt != nil {
				err = executeStoring(id, ctx, cipher, session, authModel, env, presentation, binding)
				return receipt, err
			}
		}

		if err != nil {
			logrus.Error(err.Error())
		}
		return nil, err
	}

	if env.GetContentType() == common.NormalContentType {
		cipher, err := crypto.EncryptMessage(authModel.Account, env.GetCryptoNamespace(), env.GetCryptoGroup(), msg, ctx, env.GetCryptoProvider())
		if err != nil {
			logrus.Error(err.Error())
			return nil, err
		}
		err = executeStoring(id, ctx, cipher, session, authModel, env, presentation, binding)

		if err != nil {
			logrus.Error(err.Error())
			return nil, err
		}

		return nil, err
	}

	return nil, errors.New("content types doesnt fit.")

}

func executeStoring(id string, ctx context.Context, msg []byte, session connection.SessionInterface, authModel model.AuthModel, env *common.Environment, presentation bool, binding *messaging.HolderBinding) error {

	object := "credentials"

	if presentation {
		object = "presentations"
	}

	assignment := object + "[?] = ?"
	args := []interface{}{id, b64.RawStdEncoding.EncodeToString(msg)}
	if !presentation {
		if binding != nil {
			encoded, err := json.Marshal(binding)
			if err != nil {
				return err
			}
			assignment += ", holder_bindings[?] = ?"
			args = append(args, id, string(encoded))
		} else {
			assignment += ", holder_bindings = holder_bindings - ?"
			args = append(args, []string{id})
		}
	}
	queryString := fmt.Sprintf(`UPDATE ocm.credentials SET %s, locked=False, last_update_timestamp=toTimestamp(now()) WHERE 
																  		  accountPartition=? AND 
																					region=? AND 
																					country=? AND
																					account=? AND
																					tenant=?;`, assignment)
	args = append(args,
		env.GetAccountPartition(authModel.Account),
		authModel.Region,
		authModel.Country,
		authModel.Account,
		authModel.TenantId)
	return session.Query(queryString, args...).WithContext(ctx).Exec()
}
