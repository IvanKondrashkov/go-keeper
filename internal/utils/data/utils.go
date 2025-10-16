package data

import (
	"encoding/json"
	"fmt"

	pb "github.com/IvanKondrashkov/go-keeper/internal/proto"
)

// SerializeData сериализует данные в JSON в зависимости от типа
func SerializeData(dataType pb.DataType, data *pb.DataContainer) ([]byte, error) {
	switch dataType {
	case pb.DataType_LOGIN_PASSWORD:
		return json.Marshal(data.GetLoginPassword())
	case pb.DataType_TEXT:
		return json.Marshal(data.GetText())
	case pb.DataType_CARD:
		return json.Marshal(data.GetCard())
	case pb.DataType_BINARY:
		return data.GetBinary(), nil
	default:
		return nil, fmt.Errorf("unsupported data type: %v", dataType)
	}
}

// DeserializeData десериализует данные из JSON в зависимости от типа
func DeserializeData(dataType pb.DataType, data []byte) (*pb.DataContainer, error) {
	container := &pb.DataContainer{}

	switch dataType {
	case pb.DataType_LOGIN_PASSWORD:
		var loginData pb.LoginPasswordData
		if err := json.Unmarshal(data, &loginData); err != nil {
			return nil, err
		}
		container.Data = &pb.DataContainer_LoginPassword{
			LoginPassword: &loginData,
		}
	case pb.DataType_TEXT:
		var textData pb.TextData
		if err := json.Unmarshal(data, &textData); err != nil {
			return nil, err
		}
		container.Data = &pb.DataContainer_Text{
			Text: &textData,
		}
	case pb.DataType_CARD:
		var cardData pb.CardData
		if err := json.Unmarshal(data, &cardData); err != nil {
			return nil, err
		}
		container.Data = &pb.DataContainer_Card{
			Card: &cardData,
		}
	case pb.DataType_BINARY:
		container.Data = &pb.DataContainer_Binary{
			Binary: data,
		}
	default:
		return nil, fmt.Errorf("unsupported data type: %v", dataType)
	}
	return container, nil
}
