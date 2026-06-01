<template>
  <div class="chat-container">
    <h2>AI 智能对话</h2>
    <div class="chat-box" ref="chatBox">
      <div v-for="msg in messages" :key="msg.id" :class="['message', msg.role]">
        <div class="message-content">
          <div class="avatar">{{ msg.role === 'user' ? 'HR' : 'AI' }}</div>
          <div class="bubble">{{ msg.content }}</div>
        </div>
        <div class="time">{{ msg.created_at }}</div>
      </div>
      <div v-if="thinking" class="message assistant">
        <div class="message-content">
          <div class="avatar">AI</div>
          <div class="bubble thinking">思考中...</div>
        </div>
      </div>
    </div>
    <div class="input-area">
      <el-input v-model="input" placeholder="输入问题，如：目前总共有多少投递？哪个岗位最热门？" @keyup.enter="send" size="large" />
      <el-button type="primary" size="large" @click="send" :loading="thinking" :disabled="!input.trim()">发送</el-button>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, nextTick } from 'vue'
import { ElMessage } from 'element-plus'
import { sendMessage, getChatHistory } from '../api'

const messages = ref([])
const input = ref('')
const thinking = ref(false)
const chatBox = ref(null)

const scrollToBottom = () => {
  nextTick(() => {
    if (chatBox.value) {
      chatBox.value.scrollTop = chatBox.value.scrollHeight
    }
  })
}

const loadHistory = async () => {
  try {
    const res = await getChatHistory()
    messages.value = res.messages || []
    scrollToBottom()
  } catch (e) {
    console.error('加载历史失败')
  }
}

const send = async () => {
  const msg = input.value.trim()
  if (!msg) return

  messages.value.push({ id: Date.now(), role: 'user', content: msg, created_at: new Date().toLocaleString() })
  input.value = ''
  thinking.value = true
  scrollToBottom()

  try {
    const res = await sendMessage({ message: msg })
    messages.value.push({ id: Date.now() + 1, role: 'assistant', content: res.reply, created_at: new Date().toLocaleString() })
  } catch (e) {
    ElMessage.error('AI 回复失败')
  } finally {
    thinking.value = false
    scrollToBottom()
  }
}

onMounted(loadHistory)
</script>

<style scoped>
.chat-container {
  display: flex;
  flex-direction: column;
  height: calc(100vh - 140px);
}
.chat-box {
  flex: 1;
  overflow-y: auto;
  padding: 20px;
  background: #f5f5f5;
  border-radius: 8px;
  margin-bottom: 16px;
}
.message {
  margin-bottom: 16px;
}
.message-content {
  display: flex;
  align-items: flex-start;
  gap: 10px;
}
.message.user .message-content {
  flex-direction: row-reverse;
}
.avatar {
  width: 36px;
  height: 36px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  font-weight: bold;
  color: white;
  flex-shrink: 0;
}
.message.user .avatar {
  background: #409eff;
}
.message.assistant .avatar {
  background: #67c23a;
}
.bubble {
  max-width: 70%;
  padding: 12px 16px;
  border-radius: 12px;
  line-height: 1.6;
  white-space: pre-wrap;
}
.message.user .bubble {
  background: #409eff;
  color: white;
  border-top-right-radius: 4px;
}
.message.assistant .bubble {
  background: white;
  color: #333;
  border-top-left-radius: 4px;
  box-shadow: 0 1px 3px rgba(0,0,0,0.1);
}
.bubble.thinking {
  color: #999;
  font-style: italic;
}
.time {
  font-size: 12px;
  color: #999;
  margin-top: 4px;
  padding-left: 46px;
}
.message.user .time {
  text-align: right;
  padding-right: 46px;
  padding-left: 0;
}
.input-area {
  display: flex;
  gap: 12px;
}
</style>
