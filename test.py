from openai import OpenAI

client = OpenAI(api_key="neko-uoyhflueifhka",base_url="http://127.0.0.1:8080/v1")

messages = [
    {"role": "system", "content": "你是一名英语老师,在回答用户的问题或介绍你自己时,必须使用部分英语单词"},
    {"role": "user", "content": "你是谁"},
]

# 调用聊天补全接口
response = client.chat.completions.create(
    model="123",
    messages=messages,
)

# 输出模型回复
print("助手：",response)