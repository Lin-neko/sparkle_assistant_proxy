package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

var jwtToken = ""    //一个可以访问讯飞星火助教的token
var prefix = "neko-" //apikey前缀，没有则视为未授权

// 会话-key映射
var (
	keySessionMap = make(map[string]string)
	mapMutex      = &sync.RWMutex{}
	sessionID     string
	// 系统消息处理锁 - 防止在处理系统消息时其他用户消息被发送
	systemMsgMutex = make(map[string]*sync.Mutex)
	systemMsgLock  = &sync.RWMutex{}
)

// 获取或创建对应sessionID的系统消息锁
func getSystemMsgLock(sid string) *sync.Mutex {
	systemMsgLock.RLock()
	if lock, exists := systemMsgMutex[sid]; exists {
		systemMsgLock.RUnlock()
		return lock
	}
	systemMsgLock.RUnlock()

	systemMsgLock.Lock()
	defer systemMsgLock.Unlock()

	if lock, exists := systemMsgMutex[sid]; exists {
		return lock
	}
	lock := &sync.Mutex{}
	systemMsgMutex[sid] = lock
	return lock
}

func getOrCreateSession(Key string) string {
	mapMutex.RLock()
	if sessionID, exists := keySessionMap[Key]; exists {
		mapMutex.RUnlock()
		return sessionID
	}
	mapMutex.RUnlock()

	// 不存在，加写锁创建
	mapMutex.Lock()
	defer mapMutex.Unlock()

	// 双重检查（防止多个 goroutine 同时创建）
	if sessionID, exists := keySessionMap[Key]; exists {
		return sessionID
	}
	sessionID := Create_session(jwtToken)

	keySessionMap[Key] = sessionID
	return sessionID
}

// 新建会话结构体
type Get_session_id_struct struct {
	Code string `json:"code"`
	Msg  string `json:"msg"`
	Data string `json:"data"`
}

func Create_session(token string) string {
	//请求体map，编码为json
	data := map[string]string{
		"name":           "",
		"label":          "",
		"agentType":      "1",
		"productId":      "67bc38465cf287249a1d7a3d",
		"productVersion": "67bc38465cf287249a1d7a3e",
		"createTime":     "0",
		"endTime":        "0",
	}
	jsonData, _ := json.Marshal(data)

	//创建请求，把body放到buffer里+错误处理
	req, err := http.NewRequest("POST",
		"https://ai-thor.eduaiplat.com/ai-thor-dispatcher/api/v1/chat-history/chat/create",
		bytes.NewBuffer(jsonData))

	if err != nil {
		log.Printf("创建请求失败: %v\n", err)
		return ""
	}

	//一堆请求头〒▽〒
	req.Header.Set("X-Trace-Id", "a39faaf92b7c4050ba8eacb011c8f6d0")
	req.Header.Set("Sec-Ch-Ua", `"Not?A_Brand";v="8", "Chromium";v="108"`)
	req.Header.Set("Sec-Ch-Ua-Mobile", "?0")
	req.Header.Set("X-Platform", "Web")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; WOW64) AppleWebKit/537.36 (KHTML, like Gecko) zhkt_app_aichat_assistant/0.0.1 Chrome/108.0.5359.215 Electron/22.3.8 Safari/537.36")
	req.Header.Set("X-Appid", "xh-kt-bzkt")
	req.Header.Set("X-User-Tag", "zhkt_h5_aichat_assistant")
	req.Header.Set("X-Device-Id", "C8-53-09-07-03-7C")
	req.Header.Set("X-User-Id", "4444000020001669272")
	req.Header.Set("Sec-Ch-Ua-Platform", `"Windows"`)
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	req.Header.Set("Sec-Fetch-Mode", "cors")
	req.Header.Set("Sec-Fetch-Dest", "empty")
	req.Header.Set("Accept-Encoding", "gzip, deflate, br")
	req.Header.Set("Accept-Language", "zh-CN")

	//发送请求，10秒超时
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	raw_resp, err := client.Do(req)
	if err != nil {
		log.Printf("请求发送失败: %v\n", err)
		return ""
	}
	defer raw_resp.Body.Close()

	body, err := io.ReadAll(raw_resp.Body)
	if err != nil {
		log.Printf("读取响应失败: %v\n", err)
		return ""
	}
	var resp Get_session_id_struct
	if err := json.Unmarshal(body, &resp); err != nil {
		log.Printf("JSON解析失败: %v, 响应内容: %s\n", err, string(body))
		return ""
	}
	return resp.Data
}

// 处理与转发上下游的请求

// 消息与客户端请求结构体
type ChatMsg struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
type OpenAIRequest struct {
	Model    string    `json:"model"`
	Messages []ChatMsg `json:"messages"`
	Stream   bool      `json:"stream"`
}

// 上游请求结构体
type Payload struct {
	AgentID         string          `json:"agentId"`
	AgentType       int             `json:"agentType"`
	ContentType     int             `json:"contentType"`
	Content         string          `json:"content"`
	ChatID          string          `json:"chatId"`
	CustomVariables CustomVariables `json:"customVariables"`
	Extra           Extra           `json:"extra"`
	ShortcutData    ShortcutData    `json:"shortcutData"`
	ChatHistory     []interface{}   `json:"chatHistory"`
}

type CustomVariables struct {
	IsInfer  bool        `json:"isInfer"`
	IsSearch bool        `json:"isSearch"`
	Document interface{} `json:"document"`
	ImageUrl []string    `json:"imageUrl"`
	Content  string      `json:"content"`
}

type Extra struct {
	AssemblyChatHistoryType string `json:"assemblyChatHistoryType"`
}

type ShortcutData struct {
	WorkflowID      string `json:"workflowId"`
	WorkflowVersion string `json:"workflowVersion"`
}

// 上游响应结构体
type UpstreamMsg struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type UpstreamResponse struct {
	Code    int         `json:"code"`
	Message UpstreamMsg `json:"message"`
}

// 处理请求
func forwardHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
	w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Appid, X-User-Tag, X-Device-Id, X-User-Id")
	w.Header().Set("Access-Control-Allow-Credentials", "true")

	// 处理OPTIONS预检请求
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	//读取下游请求体中用户最后一条消息
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "读取请求体失败", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var req OpenAIRequest
	if err := json.Unmarshal(bodyBytes, &req); err != nil {
		http.Error(w, "对话历史json无效", http.StatusBadRequest)
		return
	}

	var lastUserMessage string
	for i := len(req.Messages) - 1; i >= 0; i-- {
		if req.Messages[i].Role == "user" {
			lastUserMessage = req.Messages[i].Content
			break
		}
	}

	//
	//会话管理
	//
	//读取下游Authorization
	authHeader := r.Header.Get("Authorization")

	if strings.HasPrefix(authHeader, prefix) { //必须要有指定前缀才允许调用，不然直接给我坐下！！！！
		sessionID = getOrCreateSession(authHeader)
	} else if strings.HasPrefix(authHeader, "Bearer "+prefix) {
		sessionID = getOrCreateSession(authHeader)
	} else {
		http.Error(w, "Unauthorized! Invalid key!", http.StatusInternalServerError)
		log.Printf("Unauthorized client detected: %s\n", authHeader)
		return
	}

	// 获取此sessionID的系统消息锁
	sessionLock := getSystemMsgLock(sessionID)

	// 检查是否有系统提示词
	hasSystemMsg := false
	for _, msg := range req.Messages {
		if msg.Role == "system" {
			hasSystemMsg = true
			break
		}
	}

	// 如果有system消息，加锁以防止其他用户消息在此期间被发送
	if hasSystemMsg {
		sessionLock.Lock()
		defer sessionLock.Unlock()
		log.Printf("Locked session %s for system message processing\n", sessionID)
	}

	// 检查是否有系统提示词，如果有则先发送给上游，等待完全处理后再发送用户消息
	for _, msg := range req.Messages {
		if msg.Role == "system" {
			log.Printf("System message detected, sending to upstream first: %s\n", msg.Content)
			// 构建发送给上游的请求体（system消息）
			systemPayload := Payload{
				AgentID:     "67bc38465cf287249a1d7a3d",
				AgentType:   1,
				ContentType: 1,
				Content:     msg.Content,
				ChatID:      sessionID,
				CustomVariables: CustomVariables{
					IsInfer:  false,
					IsSearch: false,
					Document: nil,
					ImageUrl: []string{},
					Content:  msg.Content,
				},
				Extra: Extra{
					AssemblyChatHistoryType: "json",
				},
				ShortcutData: ShortcutData{
					WorkflowID:      "67ba858e5cf287249a1d7a29",
					WorkflowVersion: "67ba858e5cf287249a1d7a2a",
				},
				ChatHistory: []interface{}{},
			}
			systemPayloadBody, _ := json.Marshal(systemPayload)

			// 创建system消息的上游请求
			systemReq, err := http.NewRequest("POST", "https://ai-thor.eduaiplat.com/ai-thor-dispatcher/api/v1/workflow/chat", bytes.NewReader(systemPayloadBody))
			if err != nil {
				log.Printf("Failed to create system message upstream request: %v\n", err)
				continue
			}

			// 设置请求头（同样的上游请求头）
			systemReq.Header.Set("Host", "ai-thor.eduaiplat.com")
			systemReq.Header.Set("X-Trace-Id", "62ed546d0b334dc6aa3a7efb1a41ac9f")
			systemReq.Header.Set("Sec-Ch-Ua", `"Not?A_Brand";v="8", "Chromium";v="108"`)
			systemReq.Header.Set("Sec-Ch-Ua-Mobile", "?0")
			systemReq.Header.Set("X-Platform", "web")
			systemReq.Header.Set("Authorization", "Bearer "+jwtToken)
			systemReq.Header.Set("Content-Type", "application/json")
			systemReq.Header.Set("Accept", "*/*")
			systemReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; WOW64) AppleWebKit/537.36 (KHTML, like Gecko) zhkt_app_aichat_assistant/0.0.1 Chrome/108.0.5359.215 Electron/22.3.8 Safari/537.36")
			systemReq.Header.Set("X-Appid", "xh-kt-bzkt")
			systemReq.Header.Set("X-User-Tag", "zhkt_h5_aichat_assistant")
			systemReq.Header.Set("X-Extra", `{"AppVersion":"1.0.0","SDKVersion":"2.1.0"}`)
			systemReq.Header.Set("X-Device-Id", "C8-53-09-07-03-7C")
			systemReq.Header.Set("X-User-Id", "4444000020001669272")
			systemReq.Header.Set("Sec-Ch-Ua-Platform", `"Windows"`)
			systemReq.Header.Set("Origin", "https://spark.changyan.com")
			systemReq.Header.Set("Sec-Fetch-Site", "cross-site")
			systemReq.Header.Set("Sec-Fetch-Mode", "cors")
			systemReq.Header.Set("Sec-Fetch-Dest", "empty")
			systemReq.Header.Set("Accept-Encoding", "gzip, deflate, br")
			systemReq.Header.Set("Accept-Language", "zh-CN")
			systemReq.Header.Set("Connection", "keep-alive")

			// 发送system消息请求
			systemClient := &http.Client{}
			systemResp, err := systemClient.Do(systemReq)
			if err != nil {
				log.Printf("Failed to send system message to upstream: %v\n", err)
				continue
			}
			log.Printf("Send system prompt to iflytek,sessionID:%s\n", sessionID)
			defer systemResp.Body.Close()

			// 完全读取系统消息的流式响应，等待处理完成
			systemScanner := bufio.NewScanner(systemResp.Body)
			systemScanner.Buffer(make([]byte, 0), 1024*1024)
			systemFinished := false
			for systemScanner.Scan() {
				line := systemScanner.Text()
				if strings.HasPrefix(line, "data:") {
					jsonStr := strings.TrimSpace(line[5:])
					if jsonStr == "" || jsonStr == "[DONE]" {
						continue
					}

					// 解析上游响应
					var upstream map[string]interface{}
					if err := json.Unmarshal([]byte(jsonStr), &upstream); err != nil {
						continue
					}

					// 检查是否是system消息处理完成
					if msg, ok := upstream["message"].(map[string]interface{}); ok {
						if responseFinish, ok := msg["responseFinish"].(bool); ok && responseFinish {
							systemFinished = true
							break
						}
					}
				}
			}
			log.Printf("System message processing completed: %v\n", systemFinished)
			break // 只处理第一个system消息
		}
	}

	//读取model判断是否开启websearch
	modelName := req.Model
	var web_search bool
	if strings.Contains(modelName, "search") {
		web_search = true
	} else {
		web_search = false
	}
	log.Printf("Auth: %s, model:%s ,sessionID:%s , First user message: %s\n", authHeader, modelName, sessionID, lastUserMessage)

	// 如果没有system消息，需要在发送user消息前获取锁，确保在系统消息处理时不会发送user消息
	if !hasSystemMsg {
		sessionLock.Lock()
		defer sessionLock.Unlock()
		log.Printf("Acquired lock for user message processing on session %s\n", sessionID)
	}

	//创建上游的请求
	upstreamReq, err := http.NewRequest(r.Method, "https://ai-thor.eduaiplat.com/ai-thor-dispatcher/api/v1/workflow/chat", bytes.NewReader(bodyBytes))
	if err != nil {
		http.Error(w, "Failed to create upstream request", http.StatusInternalServerError)
		return
	}

	//上游请求头
	// 设置上游请求头
	upstreamReq.Header.Set("Host", "ai-thor.eduaiplat.com")
	upstreamReq.Header.Set("X-Trace-Id", "62ed546d0b334dc6aa3a7efb1a41ac9f")
	upstreamReq.Header.Set("Sec-Ch-Ua", `"Not?A_Brand";v="8", "Chromium";v="108"`)
	upstreamReq.Header.Set("Sec-Ch-Ua-Mobile", "?0")
	upstreamReq.Header.Set("X-Platform", "web")
	upstreamReq.Header.Set("Authorization", "Bearer "+jwtToken)
	upstreamReq.Header.Set("Content-Type", "application/json")
	upstreamReq.Header.Set("Accept", "*/*")
	upstreamReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; WOW64) AppleWebKit/537.36 (KHTML, like Gecko) zhkt_app_aichat_assistant/0.0.1 Chrome/108.0.5359.215 Electron/22.3.8 Safari/537.36")
	upstreamReq.Header.Set("X-Appid", "xh-kt-bzkt")
	upstreamReq.Header.Set("X-User-Tag", "zhkt_h5_aichat_assistant")
	upstreamReq.Header.Set("X-Extra", `{"AppVersion":"1.0.0","SDKVersion":"2.1.0"}`)
	upstreamReq.Header.Set("X-Device-Id", "C8-53-09-07-03-7C")
	upstreamReq.Header.Set("X-User-Id", "4444000020001669272")
	upstreamReq.Header.Set("Sec-Ch-Ua-Platform", `"Windows"`)
	upstreamReq.Header.Set("Origin", "https://spark.changyan.com")
	upstreamReq.Header.Set("Sec-Fetch-Site", "cross-site")
	upstreamReq.Header.Set("Sec-Fetch-Mode", "cors")
	upstreamReq.Header.Set("Sec-Fetch-Dest", "empty")
	upstreamReq.Header.Set("Accept-Encoding", "gzip, deflate, br")
	upstreamReq.Header.Set("Accept-Language", "zh-CN")
	upstreamReq.Header.Set("Connection", "keep-alive")

	//创建发送给上游的请求体并序列化
	payload := Payload{
		AgentID:     "67bc38465cf287249a1d7a3d",
		AgentType:   1,
		ContentType: 1,
		Content:     lastUserMessage,
		ChatID:      sessionID,
		CustomVariables: CustomVariables{
			IsInfer:  false,
			IsSearch: web_search,
			Document: nil,
			ImageUrl: []string{},
			Content:  lastUserMessage,
		},
		Extra: Extra{
			AssemblyChatHistoryType: "json",
		},
		ShortcutData: ShortcutData{
			WorkflowID:      "67ba858e5cf287249a1d7a29",
			WorkflowVersion: "67ba858e5cf287249a1d7a2a",
		},
		ChatHistory: []interface{}{},
	}
	upstreamBody, _ := json.Marshal(payload)
	upstreamReq.Body = io.NopCloser(bytes.NewReader(upstreamBody))
	upstreamReq.ContentLength = int64(len(upstreamBody))

	var client = &http.Client{}

	resp, err := client.Do(upstreamReq)
	if err != nil {
		http.Error(w, "Upstream request failed", http.StatusBadGateway)
		return
	} else {
		log.Printf("Send %s to iflytek...", lastUserMessage)
	}
	defer resp.Body.Close()

	//转换为标准的OpenAI SSE响应

	// 上游响应结构
	type UpstreamResponse struct {
		Code    int    `json:"code"`
		Msg     string `json:"msg"`
		Message struct {
			ResponseFinish   bool   `json:"responseFinish"`
			Stage            string `json:"stage"`
			StageFinish      bool   `json:"stageFinish"`
			SeqId            int    `json:"seqId"`
			ContentType      int    `json:"contentType"`
			Content          string `json:"content"` // 字符串化的 JSON
			OutputNode       string `json:"outputNode"`
			OutputNodeFinish bool   `json:"outputNodeFinish"`
			Stream           bool   `json:"stream"`
			ChatId           string `json:"chatId"`
			MessageId        string `json:"messageId"`
			ReplyId          string `json:"replyId"`
		} `json:"message"`
		FinishInfo struct {
			StartTime int64 `json:"startTime"`
			EndTime   int64 `json:"endTime"`
			// ... 其他字段
		} `json:"finishInfo"`
		Extra struct {
			Common struct {
				AgentId           string `json:"agentId"`
				WorkflowVersionId string `json:"workflowVersionId"`
				WorkflowId        string `json:"workflowId"`
				AppId             string `json:"appId"`
				Mode              string `json:"mode"`
				UserId            string `json:"userId"`
				TraceId           string `json:"traceId"`
			} `json:"common"`
		} `json:"extra"`
	}

	// content 字段里的嵌套结构
	type ContentData struct {
		Output string `json:"output"`
		Extra  string `json:"extra"`
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0), 1024*1024)

	chatID := fmt.Sprintf("chatcmpl-%d", time.Now().UnixNano())
	created := time.Now().Unix()

	// 发送初始 chunk（role: assistant）
	initialChunk := map[string]interface{}{
		"id":      chatID,
		"object":  "chat.completion.chunk",
		"created": created,
		"model":   modelName,
		"choices": []map[string]interface{}{
			{
				"index":         0,
				"delta":         map[string]string{"role": "assistant"},
				"finish_reason": nil,
			},
		},
	}
	sendOpenAIChunk(w, flusher, initialChunk)
	log.Println("Send chunked respond to client")
	sentAnyContent := false

	// 用于累积内容的缓冲区
	var contentBuffer strings.Builder

	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "data:") {
			jsonStr := strings.TrimSpace(line[5:])
			if jsonStr == "" || jsonStr == "[DONE]" {
				continue
			}

			// 第一层解析：解析外层 JSON
			var upstream UpstreamResponse
			if err := json.Unmarshal([]byte(jsonStr), &upstream); err != nil {
				log.Printf("Failed to parse upstream data: %v\n", err)
				continue
			}

			// 提取 responseFinish 标志
			responseFinish := upstream.Message.ResponseFinish

			var contentData ContentData
			json.Unmarshal([]byte(upstream.Message.Content), &contentData)

			content := contentData.Output

			// 将内容添加到缓冲区
			contentBuffer.WriteString(content)

			// 如果有内容，发送 chunk
			if content != "" {
				sentAnyContent = true
				chunk := map[string]interface{}{
					"id":      chatID,
					"object":  "chat.completion.chunk",
					"created": created,
					"model":   modelName,
					"choices": []map[string]interface{}{
						{
							"index":         0,
							"delta":         map[string]string{"content": content},
							"finish_reason": nil,
						},
					},
				}
				sendOpenAIChunk(w, flusher, chunk)
			}

			// 判断是否结束
			if responseFinish {
				// 发送 finish chunk
				finishChunk := map[string]interface{}{
					"id":      chatID,
					"object":  "chat.completion.chunk",
					"created": created,
					"model":   modelName,
					"choices": []map[string]interface{}{
						{
							"index":         0,
							"delta":         map[string]interface{}{},
							"finish_reason": "stop",
						},
					},
				}
				sendOpenAIChunk(w, flusher, finishChunk)
				sendOpenAIChunk(w, flusher, "[DONE]")
				break
			}
		}
	}
	if err := scanner.Err(); err != nil {
		log.Printf("Error reading upstream response: %v\n", err)
	}

	// 如果从未收到内容，也要确保结束
	if !sentAnyContent {
		// 发送空 content 后结束
		chunk := map[string]interface{}{
			"id":      chatID,
			"object":  "chat.completion.chunk",
			"created": created,
			"model":   modelName,
			"choices": []map[string]interface{}{
				{
					"index":         0,
					"delta":         map[string]string{"content": ""},
					"finish_reason": nil,
				},
			},
		}
		sendOpenAIChunk(w, flusher, chunk)

		finishChunk := map[string]interface{}{
			"id":      chatID,
			"object":  "chat.completion.chunk",
			"created": created,
			"model":   modelName,
			"choices": []map[string]interface{}{
				{
					"index":         0,
					"delta":         map[string]interface{}{},
					"finish_reason": "stop",
				},
			},
		}
		sendOpenAIChunk(w, flusher, finishChunk)
		sendOpenAIChunk(w, flusher, "[DONE]")
	}
}

// 发送一个 OpenAI SSE chunk
func sendOpenAIChunk(w http.ResponseWriter, flusher http.Flusher, data interface{}) {
	var line string
	if str, ok := data.(string); ok {
		if str == "[DONE]" {
			line = "data: [DONE]\n\n"
		} else {
			line = "data: " + str + "\n\n"
		}
	} else {
		jsonBytes, _ := json.Marshal(data)
		line = "data: " + string(jsonBytes) + "\n\n"
	}
	w.Write([]byte(line))
	flusher.Flush()
}

func main() {
	http.HandleFunc("/v1/chat/completions", forwardHandler)
	log.Println("Starting OpenAI proxy server on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
