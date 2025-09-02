package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/dgrijalva/jwt-go"
	"goapiframe/config"
	"io/ioutil"
	"log"
	"net/http"
	"strings"
	"time"
)

type ZhipuService struct {
	zpChatUrl      string
	zpChatSyncUrl  string
	zpRroChatUrl   string
	zpTurboChatUrl string
	taskFindUrl    string
	glm4Url        string
	apiKey         string
}

func NewZhipuService() *ZhipuService {
	return &ZhipuService{
		zpChatUrl:      "https://open.bigmodel.cn/api/paas/v3/model-api/chatglm_std/async-invoke",
		zpChatSyncUrl:  "https://open.bigmodel.cn/api/paas/v3/model-api/chatglm_std/invoke",
		zpRroChatUrl:   "https://open.bigmodel.cn/api/paas/v3/model-api/chatglm_pro/async-invoke",
		zpTurboChatUrl: "https://open.bigmodel.cn/api/paas/v3/model-api/chatglm_turbo/async-invoke",
		taskFindUrl:    "https://open.bigmodel.cn/api/paas/v3/model-api/-/async-invoke/",
		glm4Url:        "https://open.bigmodel.cn/api/paas/v4/chat/completions",
		apiKey:         config.Get().ZhipuApiKey,
	}
}

func (z *ZhipuService) GenerateToken(apiKey string, expSeconds int) (string, error) {
	parts := strings.Split(apiKey, ".")
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid api key format")
	}
	id := parts[0]
	secret := parts[1]

	payload := jwt.MapClaims{
		"api_key":   id,
		"exp":       time.Now().Add(time.Duration(expSeconds) * time.Second).Unix(),
		"timestamp": time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, payload)
	token.Header["sign_type"] = "SIGN"

	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func (z *ZhipuService) AiChat(content interface{}) (map[string]interface{}, error) {
	token, err := z.GenerateToken(z.apiKey, 3600)
	if err != nil {
		return nil, err
	}

	var messages map[string]interface{}
	if msg, ok := content.([]map[string]string); ok {
		messages = map[string]interface{}{
			"messages": msg,
		}
	} else if msg, ok := content.(string); ok {
		messages = map[string]interface{}{
			"prompt": map[string]string{
				"role":    "user",
				"content": msg,
			},
		}
	} else {
		return nil, fmt.Errorf("invalid content type")
	}

	jsonData, err := json.Marshal(messages)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", z.zpChatUrl, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", token)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var response map[string]interface{}
	err = json.Unmarshal(body, &response)
	if err != nil {
		return nil, err
	}

	if response["code"] != float64(200) {
		return response, nil
	}

	taskID, ok := response["data"].(map[string]interface{})["task_id"].(string)
	if !ok || taskID == "" {
		return map[string]interface{}{
			"code": 0,
			"msg":  "抱歉！没找到小主需要的结果，建议您修改提问关键字哦~",
			"data": nil,
		}, nil
	}

	return map[string]interface{}{
		"code": 1,
		"msg":  "success",
		"data": map[string]string{
			"task_id": taskID,
		},
	}, nil
}

func (z *ZhipuService) AiProChat(content interface{}) (map[string]interface{}, error) {
	token, err := z.GenerateToken(z.apiKey, 3600)
	if err != nil {
		return nil, err
	}

	var messages map[string]interface{}
	if msg, ok := content.([]map[string]string); ok {
		messages = map[string]interface{}{
			"messages": msg,
		}
	} else if msg, ok := content.(string); ok {
		messages = map[string]interface{}{
			"prompt": map[string]string{
				"role":    "user",
				"content": msg,
			},
		}
	} else {
		return nil, fmt.Errorf("invalid content type")
	}

	jsonData, err := json.Marshal(messages)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", z.zpRroChatUrl, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", token)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var response map[string]interface{}
	err = json.Unmarshal(body, &response)
	if err != nil {
		return nil, err
	}

	if response["code"] != float64(200) {
		return response, nil
	}

	taskID, ok := response["data"].(map[string]interface{})["task_id"].(string)
	if !ok || taskID == "" {
		return map[string]interface{}{
			"code": 0,
			"msg":  "抱歉！没找到小主需要的结果，建议您修改提问关键字哦~",
			"data": nil,
		}, nil
	}

	return map[string]interface{}{
		"code": 1,
		"msg":  "success",
		"data": map[string]string{
			"task_id": taskID,
		},
	}, nil
}

func (z *ZhipuService) AiChatSync(content interface{}) (map[string]interface{}, error) {
	token, err := z.GenerateToken(z.apiKey, 3600)
	if err != nil {
		return nil, err
	}

	var messages map[string]interface{}
	if msg, ok := content.([]map[string]string); ok {
		messages = map[string]interface{}{
			"messages": msg,
		}
	} else if msg, ok := content.(string); ok {
		messages = map[string]interface{}{
			"prompt": map[string]string{
				"role":    "user",
				"content": msg,
			},
		}
	} else {
		return nil, fmt.Errorf("invalid content type")
	}

	jsonData, err := json.Marshal(messages)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", z.zpChatSyncUrl, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", token)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var response map[string]interface{}
	err = json.Unmarshal(body, &response)
	if err != nil {
		return nil, err
	}

	if response["code"] != float64(200) {
		return response, nil
	}

	answer, ok := response["data"].(map[string]interface{})["choices"].([]interface{})[0].(map[string]interface{})["content"].(string)
	if !ok || answer == "" {
		return map[string]interface{}{
			"code": 0,
			"msg":  "抱歉！没找到小主需要的结果，建议您修改提问关键字哦~",
			"data": nil,
		}, nil
	}

	return map[string]interface{}{
		"code": 1,
		"msg":  "success",
		"data": map[string]string{
			"answer": strings.Trim(answer, `"`),
		},
	}, nil
}

func (z *ZhipuService) AiTurboChat(content interface{}) (map[string]interface{}, error) {
	token, err := z.GenerateToken(z.apiKey, 3600)
	if err != nil {
		return nil, err
	}

	var messages map[string]interface{}
	if msg, ok := content.([]map[string]string); ok {
		messages = map[string]interface{}{
			"messages": msg,
		}
	} else if msg, ok := content.(string); ok {
		messages = map[string]interface{}{
			"prompt": map[string]string{
				"role":    "user",
				"content": msg,
			},
		}
	} else {
		return nil, fmt.Errorf("invalid content type")
	}

	jsonData, err := json.Marshal(messages)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", z.zpTurboChatUrl, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", token)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var response map[string]interface{}
	err = json.Unmarshal(body, &response)
	if err != nil {
		return nil, err
	}

	if response["code"] != float64(200) {
		return response, nil
	}

	taskID, ok := response["data"].(map[string]interface{})["task_id"].(string)
	if !ok || taskID == "" {
		return map[string]interface{}{
			"code": 0,
			"msg":  "抱歉！没找到小主需要的结果，建议您修改提问关键字哦~",
			"data": nil,
		}, nil
	}

	return map[string]interface{}{
		"code": 1,
		"msg":  "success",
		"data": map[string]string{
			"task_id": taskID,
		},
	}, nil
}

func (z *ZhipuService) TaskResultFind(taskID string) (map[string]interface{}, error) {
	token, err := z.GenerateToken(z.apiKey, 3600)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("GET", z.taskFindUrl+taskID, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", token)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var response map[string]interface{}
	err = json.Unmarshal(body, &response)
	if err != nil {
		return nil, err
	}

	if response["code"] != float64(200) {
		return response, nil
	}

	answer, ok := response["data"].(map[string]interface{})["choices"].([]interface{})[0].(map[string]interface{})["content"].(string)
	if !ok || answer == "" {
		return map[string]interface{}{
			"code": 0,
			"msg":  "抱歉！没找到小主需要的结果，建议您修改提问关键字哦~",
			"data": nil,
		}, nil
	}

	return map[string]interface{}{
		"code": 1,
		"msg":  "success",
		"data": map[string]string{
			"task_id": taskID,
			"answer":  strings.Trim(answer, `"`),
		},
	}, nil
}

func (z *ZhipuService) Glm4flash(content interface{}) map[string]interface{} {
	token, _ := z.GenerateToken(z.apiKey, 3600)

	var messages []map[string]string
	if msgArray, ok := content.([]map[string]string); ok {
		messages = msgArray
	} else if msgStr, ok := content.(string); ok {
		messages = []map[string]string{
			{"role": "user", "content": msgStr},
		}
	} else {
		return map[string]interface{}{
			"code": 0,
			"msg":  "参数错误",
			"data": nil,
		}
	}

	payload := map[string]interface{}{
		"model":       "glm-4-air-250414",
		"messages":    messages,
		"max_tokens":  16384,
		"temperature": 0.95,
	}
	// log.Println(payload)
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return map[string]interface{}{
			"code": 0,
			"msg":  "JSON编码错误",
			"data": nil,
		}
	}

	req, err := http.NewRequest("POST", z.glm4Url, bytes.NewBuffer(payloadBytes))
	if err != nil {
		return map[string]interface{}{
			"code": 0,
			"msg":  "请求创建错误",
			"data": nil,
		}
	}

	req.Header.Set("Authorization", token)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	log.Println(err)
	if err != nil {
		return map[string]interface{}{
			"code": 0,
			"msg":  "请求发送错误",
			"data": nil,
		}
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return map[string]interface{}{
			"code": 0,
			"msg":  "响应读取错误",
			"data": nil,
		}
	}

	var response map[string]interface{}
	err = json.Unmarshal(body, &response)
	if err != nil {
		return map[string]interface{}{
			"code": 0,
			"msg":  "JSON解码错误",
			"data": nil,
		}
	}
	// log.Println(response)
	choices, ok := response["choices"].([]interface{})
	if !ok || len(choices) == 0 {
		return map[string]interface{}{
			"code": 0,
			"msg":  "抱歉！没找到小主需要的结果，建议您修改提问关键字哦~",
			"data": nil,
		}
	}

	choice, ok := choices[0].(map[string]interface{})
	if !ok {
		return map[string]interface{}{
			"code": 0,
			"msg":  "抱歉！没找到小主需要的结果，建议您修改提问关键字哦~",
			"data": nil,
		}
	}

	message, ok := choice["message"].(map[string]interface{})
	if !ok {
		return map[string]interface{}{
			"code": 0,
			"msg":  "抱歉！没找到小主需要的结果，建议您修改提问关键字哦~",
			"data": nil,
		}
	}

	answer, ok := message["content"].(string)
	if !ok || answer == "" {
		return map[string]interface{}{
			"code": 0,
			"msg":  "抱歉！没找到小主需要的结果，建议您修改提问关键字哦~",
			"data": nil,
		}
	}

	return map[string]interface{}{
		"code": 1,
		"msg":  "success",
		"data": map[string]string{
			"answer": answer,
		},
	}
}
