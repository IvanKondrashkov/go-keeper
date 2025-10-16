package client

import (
	"context"
	"encoding/json"
	"os"

	"github.com/IvanKondrashkov/go-keeper/internal/config/client"
	"github.com/IvanKondrashkov/go-keeper/internal/models"
	pb "github.com/IvanKondrashkov/go-keeper/internal/proto"

	"github.com/google/uuid"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
	"google.golang.org/grpc/metadata"
)

// NewStoreCommand создает рутовую команду сохранения данных пользователя
func NewStoreCommand(cli *Client) *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "store",
		Short: "Store user data (login, text, card, binary)",
	}

	rootCmd.AddCommand(NewStoreLoginCommand(cli))
	rootCmd.AddCommand(NewStoreTextCommand(cli))
	rootCmd.AddCommand(NewStoreCardCommand(cli))
	rootCmd.AddCommand(NewStoreBinaryCommand(cli))
	rootCmd.AddCommand(NewGetStoreCommand(cli))
	rootCmd.AddCommand(NewDeleteStoreCommand(cli))
	return rootCmd
}

// NewStoreLoginCommand создает команду сохранение данных (login)
func NewStoreLoginCommand(cli *Client) *cobra.Command {
	storeLoginCmd := &cobra.Command{
		Use:   "login [login] [password] [website]",
		Short: "Store user data (login)",
		Args:  cobra.ExactArgs(3),
		Run:   storeLoginHandler(cli),
	}

	storeLoginCmd.Flags().StringP("login", "l", "", "Username for user")
	storeLoginCmd.Flags().StringP("password", "p", "", "Password for user")
	storeLoginCmd.Flags().StringP("website", "w", "", "Website for user")
	return storeLoginCmd
}

// NewStoreTextCommand создает команду сохранение данных (text)
func NewStoreTextCommand(cli *Client) *cobra.Command {
	storeTextCmd := &cobra.Command{
		Use:   "text [path] [description]",
		Short: "Store user data (text)",
		Args:  cobra.ExactArgs(2),
		Run:   storeTextHandler(cli),
	}

	storeTextCmd.Flags().StringP("path", "p", "", "Path to file for user")
	storeTextCmd.Flags().StringP("description", "d", "", "Description file for user")
	return storeTextCmd
}

// NewStoreCardCommand создает команду сохранение данных (card)
func NewStoreCardCommand(cli *Client) *cobra.Command {
	storeCardCmd := &cobra.Command{
		Use:   "card [path]",
		Short: "Store user data (card)",
		Args:  cobra.ExactArgs(1),
		Run:   storeCardHandler(cli),
	}

	storeCardCmd.Flags().StringP("path", "p", "", "Path to file for user")
	return storeCardCmd
}

// NewStoreBinaryCommand создает команду сохранение данных (binary)
func NewStoreBinaryCommand(cli *Client) *cobra.Command {
	storeBinaryCmd := &cobra.Command{
		Use:   "binary [path]",
		Short: "Store user data (binary)",
		Args:  cobra.ExactArgs(1),
		Run:   storeBinaryHandler(cli),
	}

	storeBinaryCmd.Flags().StringP("path", "p", "", "Path to file for user")
	return storeBinaryCmd
}

// NewGetStoreCommand создает команду получения данных (login, text, card, binary)
func NewGetStoreCommand(cli *Client) *cobra.Command {
	getStoreCmd := &cobra.Command{
		Use:   "get [record]",
		Short: "Get user data",
		Args:  cobra.ExactArgs(1),
		Run:   getStoreHandler(cli),
	}

	getStoreCmd.Flags().StringP("record", "r", "", "Record id for data")
	return getStoreCmd
}

// NewDeleteStoreCommand создает команду удаления данных (login, text, card, binary)
func NewDeleteStoreCommand(cli *Client) *cobra.Command {
	deleteStoreCmd := &cobra.Command{
		Use:   "delete [record]",
		Short: "Delete user data",
		Args:  cobra.ExactArgs(1),
		Run:   deleteStoreHandler(cli),
	}

	deleteStoreCmd.Flags().StringP("record", "r", "", "Record id for data")
	return deleteStoreCmd
}

// storeLoginHandler сохранение данных (login)
func storeLoginHandler(cli *Client) func(cmd *cobra.Command, args []string) {
	return func(cmd *cobra.Command, args []string) {
		login := args[0]
		password := args[1]
		website := args[2]

		ctx, cancel := context.WithTimeout(context.Background(), client.TerminationTimeout)
		defer cancel()

		md := metadata.New(map[string]string{
			"authorization": "Bearer " + cli.GetAccessToken(),
		})

		recordID := uuid.New().String()
		ctx = metadata.NewOutgoingContext(ctx, md)

		resp, err := cli.StoreData(ctx, &pb.StoreDataRequest{
			RecordId: &recordID,
			Type:     pb.DataType_LOGIN_PASSWORD.Enum(),
			Data: &pb.DataContainer{
				Data: &pb.DataContainer_LoginPassword{
					LoginPassword: &pb.LoginPasswordData{
						Login:    &login,
						Password: &password,
						Website:  &website,
					},
				},
			},
		})
		if err != nil {
			cli.Logger.Log.Error("Store failed:", zap.Error(err))
			return
		}

		cli.Logger.Log.Info("Record ID:", zap.String("recordID", *resp.RecordId))
		cli.Logger.Log.Info("Successfully store login data user:", zap.String("login", login))
	}
}

// storeTextHandler сохранение данных (text)
func storeTextHandler(cli *Client) func(cmd *cobra.Command, args []string) {
	return func(cmd *cobra.Command, args []string) {
		path := args[0]
		description := args[1]

		binary, err := os.ReadFile(path)
		if err != nil {
			cli.Logger.Log.Error("Failed to read file", zap.String("path", path), zap.Error(err))
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), client.TerminationTimeout)
		defer cancel()

		md := metadata.New(map[string]string{
			"authorization": "Bearer " + cli.GetAccessToken(),
		})

		recordID := uuid.New().String()
		ctx = metadata.NewOutgoingContext(ctx, md)

		content := string(binary)
		resp, err := cli.StoreData(ctx, &pb.StoreDataRequest{
			RecordId: &recordID,
			Type:     pb.DataType_TEXT.Enum(),
			Data: &pb.DataContainer{
				Data: &pb.DataContainer_Text{
					Text: &pb.TextData{
						Content:     &content,
						Description: &description,
					},
				},
			},
		})
		if err != nil {
			cli.Logger.Log.Error("Store failed:", zap.Error(err))
			return
		}

		cli.Logger.Log.Info("Record ID:", zap.String("recordID", *resp.RecordId))
		cli.Logger.Log.Info("Successfully store text data user:", zap.String("path", path), zap.String("description", description))
	}
}

// storeCardHandler сохранение данных (card)
func storeCardHandler(cli *Client) func(cmd *cobra.Command, args []string) {
	return func(cmd *cobra.Command, args []string) {
		path := args[0]

		binary, err := os.ReadFile(path)
		if err != nil {
			cli.Logger.Log.Error("Failed to read file", zap.String("path", path), zap.Error(err))
			return
		}

		var card models.Card
		err = json.Unmarshal(binary, &card)
		if err != nil {
			cli.Logger.Log.Error("Failed to unmarshal:", zap.Error(err))
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), client.TerminationTimeout)
		defer cancel()

		md := metadata.New(map[string]string{
			"authorization": "Bearer " + cli.GetAccessToken(),
		})

		recordID := uuid.New().String()
		ctx = metadata.NewOutgoingContext(ctx, md)

		resp, err := cli.StoreData(ctx, &pb.StoreDataRequest{
			RecordId: &recordID,
			Type:     pb.DataType_CARD.Enum(),
			Data: &pb.DataContainer{
				Data: &pb.DataContainer_Card{
					Card: &pb.CardData{
						Number: &card.Number,
						Holder: &card.Holder,
						Expiry: &card.Expiry,
						Cvv:    &card.Cvv,
						Bank:   &card.Bank,
					},
				},
			},
		})
		if err != nil {
			cli.Logger.Log.Error("Store failed:", zap.Error(err))
			return
		}

		cli.Logger.Log.Info("Record ID:", zap.String("recordID", *resp.RecordId))
		cli.Logger.Log.Info("Successfully store card data user:", zap.String("path", path), zap.String("number", card.Number))
	}
}

// storeBinaryHandler сохранение данных (binary)
func storeBinaryHandler(cli *Client) func(cmd *cobra.Command, args []string) {
	return func(cmd *cobra.Command, args []string) {
		path := args[0]

		binary, err := os.ReadFile(path)
		if err != nil {
			cli.Logger.Log.Error("Failed to read file", zap.String("path", path), zap.Error(err))
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), client.TerminationTimeout)
		defer cancel()

		md := metadata.New(map[string]string{
			"authorization": "Bearer " + cli.GetAccessToken(),
		})

		recordID := uuid.New().String()
		ctx = metadata.NewOutgoingContext(ctx, md)

		resp, err := cli.StoreData(ctx, &pb.StoreDataRequest{
			RecordId: &recordID,
			Type:     pb.DataType_BINARY.Enum(),
			Data: &pb.DataContainer{
				Data: &pb.DataContainer_Binary{
					Binary: binary,
				},
			},
		})
		if err != nil {
			cli.Logger.Log.Error("Store failed:", zap.Error(err))
			return
		}

		cli.Logger.Log.Info("Record ID:", zap.String("recordID", *resp.RecordId))
		cli.Logger.Log.Info("Successfully store binary data user:", zap.String("path", path), zap.Int("size_bytes", len(binary)))
	}
}

// getStoreHandler получение данных (login, text, card, binary)
func getStoreHandler(cli *Client) func(cmd *cobra.Command, args []string) {
	return func(cmd *cobra.Command, args []string) {
		record := args[0]

		ctx, cancel := context.WithTimeout(context.Background(), client.TerminationTimeout)
		defer cancel()

		md := metadata.New(map[string]string{
			"authorization": "Bearer " + cli.GetAccessToken(),
		})

		ctx = metadata.NewOutgoingContext(ctx, md)

		resp, err := cli.GetData(ctx, &pb.GetDataRequest{
			RecordId: &record,
		})
		if err != nil {
			cli.Logger.Log.Error("Get store failed:", zap.Error(err))
			return
		}

		cli.Logger.Log.Info("Record ID:", zap.String("recordID", *resp.GetRecord().Id))
		cli.Logger.Log.Info("Successfully get data user:", zap.Any("data", resp.GetData()))
	}
}

// deleteStoreHandler удаление данных (login, text, card, binary)
func deleteStoreHandler(cli *Client) func(cmd *cobra.Command, args []string) {
	return func(cmd *cobra.Command, args []string) {
		record := args[0]

		ctx, cancel := context.WithTimeout(context.Background(), client.TerminationTimeout)
		defer cancel()

		md := metadata.New(map[string]string{
			"authorization": "Bearer " + cli.GetAccessToken(),
		})

		ctx = metadata.NewOutgoingContext(ctx, md)

		_, err := cli.DeleteData(ctx, &pb.DeleteDataRequest{
			RecordId: &record,
		})
		if err != nil {
			cli.Logger.Log.Error("Delete store failed:", zap.Error(err))
			return
		}

		cli.Logger.Log.Info("Record ID:", zap.String("recordID", record))
		cli.Logger.Log.Info("Successfully delete data user")
	}
}
