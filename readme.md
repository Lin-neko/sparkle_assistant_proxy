# Sparkle Assistant Proxy

一个 OpenAI API 兼容的代理服务器，用于将请求转发到讯飞星火 AI 平台的服务。

## 📋 项目概述

Sparkle Assistant 是一个用 Go 编写的 HTTP 代理服务，它提供 OpenAI 兼容的聊天完成 API 接口。该服务接收符合 OpenAI 格式的请求，并将其转发到讯飞 AI 平台，同时以 OpenAI SSE（Server-Sent Events）流格式返回响应。

## ✨ 主要功能

- **OpenAI API 兼容**：提供的 `/v1/chat/completions` 端点，兼容OpenAI对话补全,system prompt的功能基本是残废的,其他接口还没抓
- **会话管理**：通过api-key来区别不同的会话（因为这个东西的对话记录全部存在云端，本地只能传user的输入
- **API 密钥验证**：基于key前缀的授权机制，确保只有授权的请求能够访问
- **流式响应**：支持 Server-Sent Events (SSE) 流式传输，实现实时响应
- **Web 搜索支持**：通过模型名称中包含 "search" 关键字来启用网络搜索功能

## 🚀 快速开始

### 前置要求

- Go 1.26.1 或更高版本
- （可选）Python 3.7+ 用于测试
- 一个可以访问讯飞星火助教的token(后续会做自动获取)

### 安装

```bash
git clone https://github.com/Lin-neko/sparkle_assistant_proxy.git
cd sparkle_assistant_proxy
```

### 运行服务器

```bash
go run .
```

服务器将在 `http://0.0.0.0:8080` 启动，监听 `/v1/chat/completions` 端点。


## 🔐 认证

请求必须包含有效的授权令牌：

- **前缀验证**：API 密钥必须以特定前缀开头,在`main.go`中第17行进行配置

## ⚙️ 配置

### 主要配置项

在 `main.go` 中可以修改以下配置：

- **JWT Token**：用于与讯飞服务器通信的认证令牌
- **API Key 前缀**：默认为 `neko-`，可根据需要修改
- **服务端口**：默认为 `8080`

## 📊 响应格式

### 流式响应

服务器以 OpenAI 兼容的 SSE 格式返回流式响应：

```
data: {"id":"chatcmpl-xxx","object":"chat.completion.chunk","created":1234567890,"model":"default","choices":[{"index":0,"delta":{"role":"assistant"},"finish_reason":null}]}

data: {"id":"chatcmpl-xxx","object":"chat.completion.chunk","created":1234567890,"model":"default","choices":[{"index":0,"delta":{"content":"回复内容"},"finish_reason":null}]}

data: [DONE]
```

## 🧪 测试

项目包含一个 Python 测试脚本 `test.py`：

```bash
(venv)pip install openai
(venv)python test.py
```

测试脚本演示了如何使用 OpenAI Python SDK 连接到本代理服务器。

## 🔄 工作流程

1. **客户端请求**：客户端发送 OpenAI 格式的聊天完成请求
2. **认证验证**：服务器验证请求的 API 密钥前缀
3. **会话管理**：如果没有现有会话，创建新的讯飞 AI 会话
4. **请求转发**：将请求转发到讯飞 AI 平台
5. **响应处理**：
   - 解析讯飞的响应流
   - 将响应转换为 OpenAI SSE 格式
   - 通过 HTTP 流式传输返回给客户端
6. **连接关闭**：会话结束后关闭连接
