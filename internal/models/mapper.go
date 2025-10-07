package models

import (
	pb "github.com/IvanKondrashkov/go-keeper/internal/proto"

	"google.golang.org/protobuf/types/known/timestamppb"
)

// DataRecordToDataRecordGrpc маппер для преобразования DataRecord в pb.DataRecord
func DataRecordToDataRecordGrpc(record *DataRecord) *pb.DataRecord {
	ID := record.ID.String()
	UserID := record.UserID.String()
	protoRecord := &pb.DataRecord{
		Id:            &ID,
		UserId:        &UserID,
		Type:          &record.Type,
		EncryptedData: record.EncryptedData,
		CreatedAt:     timestamppb.New(record.CreatedAt),
		UpdatedAt:     timestamppb.New(record.UpdatedAt.Time),
		Version:       &record.Version,
	}
	return protoRecord
}
