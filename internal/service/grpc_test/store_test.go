package grpc_test

import (
	"context"
	"testing"

	serverCfg "github.com/IvanKondrashkov/go-keeper/internal/config/server"
	"github.com/IvanKondrashkov/go-keeper/internal/mock"
	"github.com/IvanKondrashkov/go-keeper/internal/models"
	pb "github.com/IvanKondrashkov/go-keeper/internal/proto"
	"github.com/IvanKondrashkov/go-keeper/internal/service/grpc/interceptors/auth"
	"github.com/IvanKondrashkov/go-keeper/internal/utils/data"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestStoreData(t *testing.T) {
	server := setUpServer()
	tests := []struct {
		name     string
		dataType pb.DataType
		data     *pb.DataContainer
		status   codes.Code
	}{
		{
			name:     "login password ok",
			dataType: pb.DataType_LOGIN_PASSWORD,
			data: &pb.DataContainer{
				Data: &pb.DataContainer_LoginPassword{
					LoginPassword: &pb.LoginPasswordData{
						Login:    stringPtr("Djon"),
						Password: stringPtr("123456"),
						Website:  stringPtr("https://ya.ru/"),
					},
				},
			},
			status: codes.OK,
		},
		{
			name:     "text ok",
			dataType: pb.DataType_TEXT,
			data: &pb.DataContainer{
				Data: &pb.DataContainer_Text{
					Text: &pb.TextData{
						Content:     stringPtr("Read book today!"),
						Description: stringPtr("My file!"),
					},
				},
			},
			status: codes.OK,
		},
		{
			name:     "card ok",
			dataType: pb.DataType_CARD,
			data: &pb.DataContainer{
				Data: &pb.DataContainer_Card{
					Card: &pb.CardData{
						Number: stringPtr("5555555555554444"),
						Holder: stringPtr("JOHN DOE"),
						Expiry: stringPtr("06/26"),
						Cvv:    stringPtr("456"),
						Bank:   stringPtr("MasterCard"),
					},
				},
			},
			status: codes.OK,
		},
		{
			name:     "binary ok",
			dataType: pb.DataType_BINARY,
			data: &pb.DataContainer{
				Data: &pb.DataContainer_Binary{
					Binary: []byte("5555555555554444"),
				},
			},
			status: codes.OK,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userID := uuid.New()
			recordID := uuid.New()
			recordIDStr := recordID.String()

			req := &pb.StoreDataRequest{
				RecordId: &recordIDStr,
				Type:     &tt.dataType,
				Data:     tt.data,
			}

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			if tt.status == codes.OK {
				pgMock := mock.NewMockRepository(ctrl)
				pgMock.EXPECT().BeginTx(gomock.Any()).Return(nil, nil)
				pgMock.EXPECT().StoreData(gomock.Any(), nil, gomock.Any()).Return(&recordID, nil)
				pgMock.EXPECT().Commit(gomock.Any(), nil).Return(nil)

				if tt.dataType == pb.DataType_BINARY {
					s3Mock := mock.NewMockS3Repository(ctrl)
					s3Mock.EXPECT().StoreBinaryData(gomock.Any(), gomock.Any()).Return(uuid.New().String(), nil)
					server.S3Repository = s3Mock
				}

				server.Repository = pgMock
				ctx := context.Background()
				ctx = auth.SetContextUserID(ctx, userID)
				resp, err := server.StoreData(ctx, req)
				if st, ok := status.FromError(err); ok {
					assert.Equal(t, tt.status, st.Code())
				}

				assert.NotNil(t, resp)
				assert.NotEmpty(t, resp.GetRecordId())
			}
		})
	}
}

func TestGetData(t *testing.T) {
	server := setUpServer()
	tests := []struct {
		name   string
		record *models.DataRecord
		data   *pb.DataContainer
		status codes.Code
	}{
		{
			name: "login password ok",
			record: &models.DataRecord{
				ID:     uuid.New(),
				UserID: uuid.New(),
				Type:   pb.DataType_LOGIN_PASSWORD,
			},
			data: &pb.DataContainer{
				Data: &pb.DataContainer_LoginPassword{
					LoginPassword: &pb.LoginPasswordData{
						Login:    stringPtr("Djon"),
						Password: stringPtr("123456"),
						Website:  stringPtr("https://ya.ru/"),
					},
				},
			},
			status: codes.OK,
		},
		{
			name: "text ok",
			record: &models.DataRecord{
				ID:     uuid.New(),
				UserID: uuid.New(),
				Type:   pb.DataType_TEXT,
			},
			data: &pb.DataContainer{
				Data: &pb.DataContainer_Text{
					Text: &pb.TextData{
						Content:     stringPtr("Read book today!"),
						Description: stringPtr("My file!"),
					},
				},
			},
			status: codes.OK,
		},
		{
			name: "card ok",
			record: &models.DataRecord{
				ID:     uuid.New(),
				UserID: uuid.New(),
				Type:   pb.DataType_CARD,
			},
			data: &pb.DataContainer{
				Data: &pb.DataContainer_Card{
					Card: &pb.CardData{
						Number: stringPtr("5555555555554444"),
						Holder: stringPtr("JOHN DOE"),
						Expiry: stringPtr("06/26"),
						Cvv:    stringPtr("456"),
						Bank:   stringPtr("MasterCard"),
					},
				},
			},
			status: codes.OK,
		},
		{
			name: "binary ok",
			record: &models.DataRecord{
				ID:     uuid.New(),
				UserID: uuid.New(),
				Type:   pb.DataType_BINARY,
			},
			data: &pb.DataContainer{
				Data: &pb.DataContainer_Binary{
					Binary: []byte("5555555555554444"),
				},
			},
			status: codes.OK,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recordID := uuid.New()
			recordIDStr := recordID.String()

			req := &pb.GetDataRequest{
				RecordId: &recordIDStr,
			}

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			bytea, _ := data.SerializeData(tt.record.Type, tt.data)
			encryptionKey := server.CryptoManager.DeriveKey(serverCfg.AuthKey, []byte(tt.record.UserID.String()))
			encryptedData, _ := server.CryptoManager.EncryptData(bytea, encryptionKey)
			tt.record.EncryptedData = encryptedData

			if tt.status == codes.OK {
				pgMock := mock.NewMockRepository(ctrl)
				pgMock.EXPECT().GetData(gomock.Any(), gomock.Any(), gomock.Any()).Return(tt.record, nil)

				if tt.record.Type == pb.DataType_BINARY {
					s3Mock := mock.NewMockS3Repository(ctrl)
					s3Mock.EXPECT().GetBinaryData(gomock.Any(), gomock.Any()).Return(bytea, nil)
					server.S3Repository = s3Mock
				}

				server.Repository = pgMock
				ctx := context.Background()
				ctx = auth.SetContextUserID(ctx, tt.record.UserID)
				resp, err := server.GetData(ctx, req)
				if st, ok := status.FromError(err); ok {
					assert.Equal(t, tt.status, st.Code())
				}

				assert.NotNil(t, resp)
				assert.NotEmpty(t, resp.GetRecord())
				assert.NotEmpty(t, resp.GetData())
			}
		})
	}
}

func TestDeleteData(t *testing.T) {
	server := setUpServer()
	tests := []struct {
		name   string
		record *models.DataRecord
		data   *pb.DataContainer
		status codes.Code
	}{
		{
			name: "login password ok",
			record: &models.DataRecord{
				ID:     uuid.New(),
				UserID: uuid.New(),
				Type:   pb.DataType_LOGIN_PASSWORD,
			},
			data: &pb.DataContainer{
				Data: &pb.DataContainer_LoginPassword{
					LoginPassword: &pb.LoginPasswordData{
						Login:    stringPtr("Djon"),
						Password: stringPtr("123456"),
						Website:  stringPtr("https://ya.ru/"),
					},
				},
			},
			status: codes.OK,
		},
		{
			name: "text ok",
			record: &models.DataRecord{
				ID:     uuid.New(),
				UserID: uuid.New(),
				Type:   pb.DataType_TEXT,
			},
			data: &pb.DataContainer{
				Data: &pb.DataContainer_Text{
					Text: &pb.TextData{
						Content:     stringPtr("Read book today!"),
						Description: stringPtr("My file!"),
					},
				},
			},
			status: codes.OK,
		},
		{
			name: "card ok",
			record: &models.DataRecord{
				ID:     uuid.New(),
				UserID: uuid.New(),
				Type:   pb.DataType_CARD,
			},
			data: &pb.DataContainer{
				Data: &pb.DataContainer_Card{
					Card: &pb.CardData{
						Number: stringPtr("5555555555554444"),
						Holder: stringPtr("JOHN DOE"),
						Expiry: stringPtr("06/26"),
						Cvv:    stringPtr("456"),
						Bank:   stringPtr("MasterCard"),
					},
				},
			},
			status: codes.OK,
		},
		{
			name: "binary ok",
			record: &models.DataRecord{
				ID:     uuid.New(),
				UserID: uuid.New(),
				Type:   pb.DataType_BINARY,
			},
			data: &pb.DataContainer{
				Data: &pb.DataContainer_Binary{
					Binary: []byte("5555555555554444"),
				},
			},
			status: codes.OK,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recordID := uuid.New()
			recordIDStr := recordID.String()

			req := &pb.DeleteDataRequest{
				RecordId: &recordIDStr,
			}

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			bytea, _ := data.SerializeData(tt.record.Type, tt.data)
			encryptionKey := server.CryptoManager.DeriveKey(serverCfg.AuthKey, []byte(tt.record.UserID.String()))
			encryptedData, _ := server.CryptoManager.EncryptData(bytea, encryptionKey)
			tt.record.EncryptedData = encryptedData

			if tt.status == codes.OK {
				pgMock := mock.NewMockRepository(ctrl)
				pgMock.EXPECT().BeginTx(gomock.Any()).Return(nil, nil)
				pgMock.EXPECT().GetData(gomock.Any(), gomock.Any(), gomock.Any()).Return(tt.record, nil)
				pgMock.EXPECT().DeleteData(gomock.Any(), nil, gomock.Any(), gomock.Any()).Return(nil)
				pgMock.EXPECT().Commit(gomock.Any(), nil).Return(nil)

				if tt.record.Type == pb.DataType_BINARY {
					s3Mock := mock.NewMockS3Repository(ctrl)
					s3Mock.EXPECT().DeleteBinaryData(gomock.Any(), gomock.Any()).Return(nil)
					server.S3Repository = s3Mock
				}

				server.Repository = pgMock
				ctx := context.Background()
				ctx = auth.SetContextUserID(ctx, tt.record.UserID)
				resp, err := server.DeleteData(ctx, req)
				if st, ok := status.FromError(err); ok {
					assert.Equal(t, tt.status, st.Code())
				}

				assert.NotNil(t, resp)
			}
		})
	}
}

func TestSync(t *testing.T) {
	server := setUpServer()
	tests := []struct {
		name   string
		record *models.DataRecord
		data   *pb.DataContainer
		status codes.Code
	}{
		{
			name: "login password ok",
			record: &models.DataRecord{
				ID:     uuid.New(),
				UserID: uuid.New(),
				Type:   pb.DataType_LOGIN_PASSWORD,
			},
			data: &pb.DataContainer{
				Data: &pb.DataContainer_LoginPassword{
					LoginPassword: &pb.LoginPasswordData{
						Login:    stringPtr("Djon"),
						Password: stringPtr("123456"),
						Website:  stringPtr("https://ya.ru/"),
					},
				},
			},
			status: codes.OK,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := &pb.SyncRequest{}

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			bytea, _ := data.SerializeData(tt.record.Type, tt.data)
			encryptionKey := server.CryptoManager.DeriveKey(serverCfg.AuthKey, []byte(tt.record.UserID.String()))
			encryptedData, _ := server.CryptoManager.EncryptData(bytea, encryptionKey)
			tt.record.EncryptedData = encryptedData

			if tt.status == codes.OK {
				records := make([]*models.DataRecord, 0, 1)
				records = append(records, tt.record)
				pgMock := mock.NewMockRepository(ctrl)
				pgMock.EXPECT().Sync(gomock.Any(), gomock.Any()).Return(records, nil)

				server.Repository = pgMock
				ctx := context.Background()
				ctx = auth.SetContextUserID(ctx, tt.record.UserID)
				resp, err := server.Sync(ctx, req)
				if st, ok := status.FromError(err); ok {
					assert.Equal(t, tt.status, st.Code())
				}

				assert.NotNil(t, resp)
				assert.NotEmpty(t, resp.GetRecords())
			}
		})
	}
}

// Вспомогательная функция для создания указателей на строки
func stringPtr(s string) *string {
	return &s
}
