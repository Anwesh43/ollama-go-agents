package clients

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

type OllamaMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type OllamaClient struct {
	model    string
	client   *http.Client
	messages []OllamaMessage
}

type OllamaResponse struct {
	Model      string `json:"model"`
	Response   string `json:"response"`
	Done       bool   `json:"done"`
	Created_At string `json:"created_at"`
}

type OllamaResponseHistory struct {
	Model      string        `json:"model"`
	Message    OllamaMessage `json:"message"`
	Done       bool          `json:"done"`
	Created_At string        `json:"created_at"`
}

type StreamHandler = func(message string)

func (omc *OllamaClient) CreatePostCall(url string, body map[string]interface{}) (error, string) {
	body["stream"] = false
	bodyBuf, err := json.Marshal(body)
	if err != nil {
		return err, ""
	}
	fmt.Println("BODY_STR", string(bodyBuf))
	req, err := http.NewRequest("POST", url, bytes.NewReader((bodyBuf)))
	res, err := omc.client.Do(req)
	if err != nil {
		return err, ""
	}
	defer res.Body.Close()
	bufRes, err := io.ReadAll(res.Body)

	if err != nil {
		return err, ""
	}
	return nil, string(bufRes)
}

func (omc *OllamaClient) CreatePostCallStream(url string, body map[string]interface{}, onStream StreamHandler, onClose StreamHandler) error {
	body["stream"] = true
	bodyBuf, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequest("POST", url, bytes.NewReader((bodyBuf)))
	res, err := omc.client.Do(req)

	if err != nil {
		return err
	}
	defer res.Body.Close()

	var message string = ""
	for {
		buf := make([]byte, 1024)
		n, err := res.Body.Read(buf)
		//fmt.Println(string(buf))
		if err == io.EOF {
			break
		}
		if err != nil {
			break
		}

		datastr := strings.ReplaceAll(string(buf), "\x00", "")
		datastr = strings.ReplaceAll(datastr, "\n", "")
		datastr = strings.TrimSpace(datastr)
		//fmt.Println(datastr)

		var streamMessage string = ""
		_, ok := body["messages"]
		//fmt.Println("Is Chat", ok)
		if ok {
			var dataHist OllamaResponseHistory
			unerr := json.Unmarshal([]byte(datastr), &dataHist)
			if unerr != nil {
				break
			}
			streamMessage = dataHist.Message.Content
		} else {
			var data OllamaResponse
			unerr := json.Unmarshal([]byte(datastr), &data)
			if unerr != nil {
				break
			}
			streamMessage = data.Response
		}
		if n > 0 {
			onStream(streamMessage)
			message = fmt.Sprintf("%s%s", message, streamMessage)
		}
	}
	onClose(message)
	return nil
}

func (omc *OllamaClient) Generate(prompt string) (error, string) {
	body := make(map[string]interface{})
	body["prompt"] = prompt
	body["model"] = omc.model

	err, res := omc.CreatePostCall("http://localhost:11434/api/generate", body)
	if err != nil {
		return err, ""
	}
	var data OllamaResponse
	json.Unmarshal([]byte(res), &data)
	return nil, data.Response
}

func (omc *OllamaClient) GenerateStream(prompt string, onStream StreamHandler, onClose StreamHandler) error {
	body := make(map[string]interface{})
	body["prompt"] = prompt
	body["model"] = omc.model

	err := omc.CreatePostCallStream("http://localhost:11434/api/generate", body, onStream, onClose)
	if err != nil {
		fmt.Println("Error", err)
	}
	return err
}

func (omc *OllamaClient) Chat(prompt string, format string) (error, string) {
	body := make(map[string]interface{})
	omc.messages = append(omc.messages, OllamaMessage{
		Role:    "user",
		Content: prompt,
	})
	body["model"] = omc.model
	body["messages"] = omc.messages
	body["format"] = format
	fmt.Println("BODY", body)
	err, res := omc.CreatePostCall("http://localhost:11434/api/chat", body)
	if err != nil {
		return err, ""
	}
	var data OllamaResponseHistory
	json.Unmarshal([]byte(res), &data)
	body["messages"] = append(omc.messages, OllamaMessage{
		Role:    "assisstant",
		Content: res,
	})
	print("DATA", res)
	f, err := os.Create("resp.json")
	if err == nil {
		f.Write([]byte(res))
		f.Close()
	}
	return nil, data.Message.Content
}

func (omc *OllamaClient) ChatStream(prompt string, onStream StreamHandler, onClose StreamHandler) error {
	body := make(map[string]interface{})
	omc.messages = append(omc.messages, OllamaMessage{
		Role:    "user",
		Content: prompt,
	})
	body["model"] = omc.model
	body["messages"] = omc.messages
	err := omc.CreatePostCallStream("http://localhost:11434/api/chat", body, onStream, func(message string) {
		body["messages"] = append(omc.messages, OllamaMessage{
			Role:    "assisstant",
			Content: message,
		})
		onClose(message)
	})
	if err != nil {
		return err
	}

	return nil
}

func NewOllamaClient(model string) OllamaClient {
	return OllamaClient{
		model:  model,
		client: &http.Client{},
	}
}

func NewOllamaClientHistory(model string, systemInstruction string) OllamaClient {
	messages := make([]OllamaMessage, 0)
	message := OllamaMessage{
		Role:    "system",
		Content: systemInstruction,
	}
	messages = append(messages, message)
	return OllamaClient{
		model:    model,
		client:   &http.Client{},
		messages: messages,
	}
}
