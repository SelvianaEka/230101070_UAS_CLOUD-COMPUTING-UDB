package ai

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
)

func MulaiChatAi() {
	client := openai.NewClient(
		option.WithBaseURL("http://localhost:8080/v1/"),
		option.WithAPIKey("saksake-karena-gak-butuh-api-key"),
	)

	ctx := context.Background()
	reader := bufio.NewReader(os.Stdin)

	var chatHistory []openai.ChatCompletionMessageParamUnion

	for {
		// Input user
		fmt.Print("\nAnda: ")

		userInput, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error membaca input:", err)
			continue
		}

		userInput = strings.TrimSpace(userInput)

		if strings.ToLower(userInput) == "keluar" {
			fmt.Println("Sampai jumpa!")
			break
		}

		// Tambahkan pesan user ke histori
		chatHistory = append(chatHistory, openai.UserMessage(userInput))

		fmt.Print("FikomBot: ")

		// Request Streaming
		stream := client.Chat.Completions.NewStreaming(
			ctx,
			openai.ChatCompletionNewParams{
				Model: openai.ChatModel("diisi-saksake"),
				Messages: chatHistory,
			},
		)
		defer stream.Close()

		var fullResponse strings.Builder

		// Membaca token secara streaming
		for stream.Next() {
			chunk := stream.Current()

			if len(chunk.Choices) == 0 {
				continue
			}

			token := chunk.Choices[0].Delta.Content
			if token == "" {
				continue
			}

			fmt.Print(token)
			fullResponse.WriteString(token)
		}

		// Cek error streaming
		if err := stream.Err(); err != nil {
			fmt.Printf("\nError saat streaming: %v\n", err)
			continue
		}

		fmt.Println()

		// Simpan jawaban AI ke histori
		chatHistory = append(
			chatHistory,
			openai.AssistantMessage(fullResponse.String()),
		)
	}
}