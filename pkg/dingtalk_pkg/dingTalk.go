package dingtalk_pkg

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	// DingTalk API endpoint for custom robots
	dingTalkWebhookURL = "https://oapi.dingtalk.com/robot/send"
)

// DingTalkResponse represents the common structure of a DingTalk API response.
type DingTalkResponse struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
}

//--- Message Payload Structs ---//

// AtPayload defines who to @ in the message.
type AtPayload struct {
	AtUserIDs []string `json:"atUserIds,omitempty"`
	IsAtAll   bool     `json:"isAtAll,omitempty"`
}

// TextPayload holds the content for a text message.
type TextPayload struct {
	Content string `json:"content"`
}

// DingTalkMessage is the top-level structure for the message payload.
type DingTalkMessage struct {
	MsgType string      `json:"msgtype"`
	Text    TextPayload `json:"text"`
	At      AtPayload   `json:"at,omitempty"`
}

// SendDingTalkTextMessage sends a custom text message to a DingTalk group.
// It handles the required timestamp and signature generation.
//
// accessToken: Your custom robot's access token (from the webhook URL).
// secret: The secret key for signing requests.
// content: The text message content to send.
// atUserIDs: A slice of user IDs to @ in the message. Can be empty.
func sendDingTalkTextMessage(accessToken, secret, content string, atUserIDs []string) error {
	// 1. Get current timestamp in milliseconds
	timestamp := time.Now().UnixMilli()

	// 2. Generate the signature
	stringToSign := fmt.Sprintf("%d\n%s", timestamp, secret)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(stringToSign))
	signData := mac.Sum(nil)
	sign := url.QueryEscape(base64.StdEncoding.EncodeToString(signData))

	// 3. Construct the full webhook URL with signature parameters
	// The sign and timestamp fields must be appended to the request URL.
	webhookURL := fmt.Sprintf("%s?access_token=%s&timestamp=%d&sign=%s",
		dingTalkWebhookURL,
		accessToken,
		timestamp,
		sign,
	)

	// 4. Create the message payload
	message := DingTalkMessage{
		MsgType: "text",
		Text: TextPayload{
			Content: content,
		},
		At: AtPayload{
			AtUserIDs: atUserIDs,
		},
	}

	// 5. Marshal the payload into JSON
	payload, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal JSON payload: %w", err)
	}

	// 6. Send the HTTP POST request
	req, err := http.NewRequest("POST", webhookURL, bytes.NewBuffer(payload))
	if err != nil {
		return fmt.Errorf("failed to create HTTP request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request to DingTalk: %w", err)
	}
	defer resp.Body.Close()

	// 7. Read and process the response
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	// Check for non-200 status codes
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("received non-200 status code: %d - %s", resp.StatusCode, string(responseBody))
	}

	// Unmarshal the response to check for API-level errors (e.g., errcode != 0)
	var dingTalkResp DingTalkResponse
	if err := json.Unmarshal(responseBody, &dingTalkResp); err != nil {
		// If unmarshalling fails, it might be a success with an empty body.
		// For robustness, we print the raw body and don't treat it as a hard error.
		fmt.Printf("DingTalk raw response: %s\n", string(responseBody))
		return nil
	}

	fmt.Printf("DingTalk API response: %+v\n", dingTalkResp)

	if dingTalkResp.ErrCode != 0 {
		return fmt.Errorf("DingTalk API error: [errcode: %d] %s", dingTalkResp.ErrCode, dingTalkResp.ErrMsg)
	}

	return nil
}

type DingTalkMsg struct {
	AccessToken string
	Secret      string
	UserIDs     []string
}

func NewDingTalkMsg() (*DingTalkMsg, error) {
	accessToken := flag.String("token", "", "钉钉机器人的 Access Token (必需)")
	secret := flag.String("secret", "", "钉钉机器人的 Secret 签名密钥 (必需)")
	atUserIDsStr := flag.String("at", "", "需要@的用户ID列表，用逗号分隔 (可选)")

	// 解析命令行传入的参数
	flag.Parse()

	if *accessToken == "" || *secret == "" {
		return nil, fmt.Errorf("错误: 缺少必需的参数: -token, -secret")
	}

	// 处理可选的 atUserIDs 参数
	var atUserIDs []string
	if *atUserIDsStr != "" {
		atUserIDs = strings.Split(*atUserIDsStr, ",")
	}

	return &DingTalkMsg{
		AccessToken: *accessToken,
		Secret:      *secret,
		UserIDs:     atUserIDs,
	}, nil
}

func (d *DingTalkMsg) SendTextMessage(content string) error {
	return sendDingTalkTextMessage(d.AccessToken, d.Secret, content, d.UserIDs)
}
