<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'

type ThemeId = 'dark' | 'light'
type ConnectionState = 'idle' | 'connecting' | 'connected' | 'closed' | 'error'
type FeedKind = 'system' | 'recv' | 'send' | 'chat' | 'warn'
type DesktopPlatform = 'darwin' | 'windows' | 'linux'

type FeedItem = {
  id: number
  time: string
  kind: FeedKind
  text: string
}

const GAME_TYPE_MAP: Record<string, string> = {
  '1': '斗地主',
  '2': '斗地主-癞子版',
  '3': '斗地主-大招版',
  '4': '跑得快',
  '5': '德州扑克',
  '6': 'Mahjong',
  '7': "liar's bar",
  '8': 'Uno',
  '9': '谁是卧底',
}

const SERVER_OPTIONS = [
  { label: '官方', value: 'ws://game.isnico.com:9998/ws' },
  { label: 'miko(不稳定测试)', value: 'ws://182.38.178.104:9998/ws' },
  { label: '小美', value: 'ws://ratel.callmejoey.org:10010/ws' },
]

const now = () =>
  new Date().toLocaleTimeString('zh-CN', {
    hour12: false,
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  })

const inferDefaultWsUrl = () => {
  if (typeof window === 'undefined') {
    return SERVER_OPTIONS[0].value
  }

  return SERVER_OPTIONS[0].value
}

const nativeSettings = window.__RATEL_DEFAULT_SETTINGS__ || {}
const nickname = ref(nativeSettings.nickname || 'jack')
const serverUrl = ref(nativeSettings.serverUrl || inferDefaultWsUrl())
const theme = ref<ThemeId>(nativeSettings.theme || 'dark')
const input = ref('')
const socket = ref<WebSocket | null>(null)
const feed = ref<FeedItem[]>([])
const interactive = ref(false)
const connectionState = ref<ConnectionState>('idle')
const connectionHint = ref('等待连接')
const roomHint = ref('未加入房间')
const gameHint = ref('大厅')
const terminalBody = ref<HTMLElement | null>(null)
const serverMenuOpen = ref(false)
const knownRoomTypes = ref<Record<string, string>>({})
const awaitingGameTypeSelection = ref(false)
const pendingCreateGameType = ref('')
const pendingJoinRoomId = ref('')
const settingsLoaded = ref(false)

const quickCommands = [
  { label: 'back', value: 'e' },
  { label: 'start', value: 's' },
]

const protocolTag = computed(() => (serverUrl.value.startsWith('wss://') ? 'WSS' : 'WS'))
const selectedServerLabel = computed(() => {
  return SERVER_OPTIONS.find((option) => option.value === serverUrl.value)?.label || 'custom'
})
const isDesktopShell = computed(() => Boolean(window.__RATEL_DESKTOP__ && window.ratelWindow))
const desktopPlatform = computed<DesktopPlatform | 'web'>(() => window.__RATEL_PLATFORM__ || 'web')
const useMacControls = computed(() => desktopPlatform.value === 'darwin')

const statusText = computed(() => {
  switch (connectionState.value) {
    case 'connected':
      return 'ONLINE'
    case 'connecting':
      return 'CONNECTING'
    case 'error':
      return 'ERROR'
    case 'closed':
      return 'CLOSED'
    default:
      return 'IDLE'
  }
})

watch([nickname, serverUrl], () => {
  if (settingsLoaded.value) {
    persistSettings()
  }
})

watch(
  feed,
  async () => {
    await nextTick()
    if (terminalBody.value) {
      terminalBody.value.scrollTop = terminalBody.value.scrollHeight
    }
  },
  { deep: true },
)

function pushFeed(kind: FeedKind, text: string) {
  feed.value.push({
    id: Date.now() + Math.floor(Math.random() * 1000),
    time: now(),
    kind,
    text,
  })
}

async function persistSettings() {
  await window.saveAppSettings?.({
    nickname: nickname.value.trim(),
    serverUrl: serverUrl.value,
    theme: theme.value,
  })
}

function updateRoomHint(text: string) {
  if (/^1\.Join\s*[\r\n]+2\.New/i.test(text)) {
    roomHint.value = '未加入房间'
    gameHint.value = '大厅'
    pendingJoinRoomId.value = ''
    pendingCreateGameType.value = ''
    awaitingGameTypeSelection.value = false
    return
  }

  if (/please select game type/i.test(text)) {
    awaitingGameTypeSelection.value = true
    return
  }

  const roomRows = [...text.matchAll(/^(\d+)\s+\*?([^\s]+)\s+\d+\s+\w+/gm)]
  if (roomRows.length) {
    const nextTypes: Record<string, string> = { ...knownRoomTypes.value }
    roomRows.forEach((match) => {
      nextTypes[match[1]] = match[2]
    })
    knownRoomTypes.value = nextTypes
  }

  const created = text.match(/create room successful,\s*id\s*:\s*(\d+)/i)
  if (created) {
    roomHint.value = `房间 ${created[1]}`
    gameHint.value = pendingCreateGameType.value || gameHint.value
    awaitingGameTypeSelection.value = false
    pendingCreateGameType.value = ''
    return
  }

  const joined = text.match(/you have joined room[:：]?\s*(\d+)/i)

  if (joined?.[1]) {
    roomHint.value = `房间 ${joined[1]}`
    gameHint.value = knownRoomTypes.value[joined[1]] || gameHint.value
    pendingJoinRoomId.value = ''
    return
  }

  if (/joined room!.*?room current has/i.test(text) && pendingJoinRoomId.value) {
    roomHint.value = `房间 ${pendingJoinRoomId.value}`
    gameHint.value = knownRoomTypes.value[pendingJoinRoomId.value] || gameHint.value
    pendingJoinRoomId.value = ''
  }
}

async function normalizeMessage(data: Blob | ArrayBuffer | string) {
  if (typeof data === 'string') {
    return data
  }

  const buffer = data instanceof Blob ? await data.arrayBuffer() : data
  return new TextDecoder('utf-8').decode(new Uint8Array(buffer))
}

function safeJsonParse<T>(raw: string): T | null {
  try {
    return JSON.parse(raw) as T
  } catch {
    return null
  }
}

function extractMessageText(raw: string) {
  const packet = safeJsonParse<{ data?: unknown }>(raw)
  if (!packet || typeof packet.data === 'undefined') {
    return raw
  }

  if (typeof packet.data === 'string') {
    return packet.data
  }

  return JSON.stringify(packet.data)
}

function connect() {
  if (!nickname.value.trim()) {
    pushFeed('warn', '昵称不能为空')
    return
  }

  if (socket.value?.readyState === WebSocket.OPEN) {
    socket.value.close(1000, 'manual close')
    return
  }

  connectionState.value = 'connecting'
  connectionHint.value = serverUrl.value
  pushFeed('system', `connecting ${serverUrl.value}`)

  const ws = new WebSocket(serverUrl.value)
  ws.binaryType = 'arraybuffer'

  ws.onopen = async () => {
    connectionState.value = 'connected'
    connectionHint.value = '已连接'
    await persistSettings()
    pushFeed('system', `connected via ${protocolTag.value}`)
    ws.send(
      JSON.stringify({
        data: JSON.stringify({
          ID: Date.now(),
          Name: nickname.value.trim(),
          Score: 100,
        }),
      }),
    )
  }

  ws.onmessage = async (event) => {
    const raw = await normalizeMessage(event.data)
    const text = extractMessageText(raw)
    const normalized = text.trim()

    if (normalized === 'INTERACTIVE_SIGNAL_START') {
      interactive.value = true
      return
    }

    if (normalized === 'INTERACTIVE_SIGNAL_STOP') {
      interactive.value = false
      return
    }

    updateRoomHint(normalized)
    pushFeed(normalized.includes('say:') ? 'chat' : 'recv', normalized)
  }

  ws.onerror = () => {
    connectionState.value = 'error'
    connectionHint.value = '连接异常'
    pushFeed('warn', 'socket error')
  }

  ws.onclose = (event) => {
    connectionState.value = 'closed'
    connectionHint.value = `code ${event.code}`
    pushFeed('system', `closed ${event.code}`)
    socket.value = null
  }

  socket.value = ws
}

function sendCommand(command = input.value) {
  const raw = command.trim()
  if (!raw || !socket.value || socket.value.readyState !== WebSocket.OPEN) {
    return
  }

  if (awaitingGameTypeSelection.value && GAME_TYPE_MAP[raw]) {
    pendingCreateGameType.value = GAME_TYPE_MAP[raw]
  } else if (/^\d+$/.test(raw) && knownRoomTypes.value[raw]) {
    pendingJoinRoomId.value = raw
  }

  const payload = interactive.value || raw.startsWith('~') ? raw : `~ ${raw}`
  socket.value.send(JSON.stringify({ data: payload }))
  pushFeed(payload.startsWith('~') ? 'chat' : 'send', payload)
  input.value = ''
}

function useQuickCommand(value: string) {
  sendCommand(value)
}

function chooseServer(option: string) {
  serverUrl.value = option
  serverMenuOpen.value = false
}

function toggleTheme() {
  theme.value = theme.value === 'dark' ? 'light' : 'dark'
  if (settingsLoaded.value) {
    persistSettings()
  }
}

function clearFeed() {
  feed.value = []
  pushFeed('system', 'screen cleared')
}

function closeWindow() {
  window.ratelWindow?.close()
}

function minimizeWindow() {
  window.ratelWindow?.minimize()
}

function toggleMaximizeWindow() {
  window.ratelWindow?.toggleMaximize()
}

function startWindowDrag() {
  window.ratelWindow?.startDrag()
}

function handleHeaderMouseDown(event: MouseEvent) {
  const target = event.target as HTMLElement | null
  if (
    target?.closest(
      'button, input, select, textarea, a, .server-picker, .window-controls, .theme-icon-btn, .action-btn, .quick-btn',
    )
  ) {
    return
  }

  startWindowDrag()
}

onMounted(() => {
  window
    .loadAppSettings?.()
    .then((settings) => {
      if (settings.nickname) {
        nickname.value = settings.nickname
      }
      if (settings.serverUrl) {
        serverUrl.value = settings.serverUrl
      }
      if (settings.theme) {
        theme.value = settings.theme
      }
    })
    .finally(() => {
      settingsLoaded.value = true
    })
  pushFeed('system', 'ratel terminal ready')
  document.addEventListener('click', onDocumentClick)
})

onBeforeUnmount(() => {
  socket.value?.close()
  document.removeEventListener('click', onDocumentClick)
})

function onDocumentClick(event: MouseEvent) {
  const target = event.target as HTMLElement | null
  if (!target?.closest('.server-picker')) {
    serverMenuOpen.value = false
  }
}
</script>

<template>
  <div class="terminal-app" :data-theme="theme">
    <div class="terminal-shell">
      <header class="terminal-header" @mousedown.left="handleHeaderMouseDown">
        <div class="terminal-title">
          <div v-if="useMacControls" class="window-controls mac-controls">
            <button
              class="window-dot red"
              type="button"
              aria-label="close window"
              :disabled="!isDesktopShell"
              @click="closeWindow"
            ></button>
            <button
              class="window-dot yellow"
              type="button"
              aria-label="minimize window"
              :disabled="!isDesktopShell"
              @click="minimizeWindow"
            ></button>
            <button
              class="window-dot green"
              type="button"
              aria-label="toggle maximize window"
              :disabled="!isDesktopShell"
              @click="toggleMaximizeWindow"
            ></button>
          </div>
          <strong>ratel-terminal</strong>
        </div>
        <div class="terminal-meta">
          <span>{{ protocolTag }}</span>
          <span>{{ statusText }}</span>
          <span>{{ interactive ? 'INPUT' : 'CHAT' }}</span>
          <button class="theme-icon-btn" type="button" @click="toggleTheme()">
            {{ theme === 'dark' ? '☀' : '☾' }}
          </button>
        </div>
      </header>

      <section class="terminal-toolbar">
        <label>
          <span>nick</span>
          <input v-model="nickname" maxlength="10" />
        </label>
        <label class="server-field">
          <span>server</span>
          <div class="server-picker">
            <button class="server-toggle" type="button" @click.stop="serverMenuOpen = !serverMenuOpen">
              <span>{{ selectedServerLabel }}</span>
              <span class="server-caret">{{ serverMenuOpen ? '▴' : '▾' }}</span>
            </button>
            <div v-if="serverMenuOpen" class="server-menu">
              <button
                v-for="option in SERVER_OPTIONS"
                :key="option.value"
                type="button"
                class="server-option"
                :data-active="serverUrl === option.value"
                @click="chooseServer(option.value)"
              >
                {{ option.label }}
              </button>
              <div
                class="server-option server-option-static"
                :data-active="!SERVER_OPTIONS.some((option) => option.value === serverUrl)"
              >
                custom
              </div>
            </div>
            <input v-model="serverUrl" />
          </div>
        </label>
        <button class="action-btn" @click="connect">
          {{ connectionState === 'connected' ? 'disconnect' : 'connect' }}
        </button>
      </section>

      <section class="terminal-status">
        <span>status: {{ connectionHint }}</span>
        <span>room: {{ roomHint }}</span>
        <span>game: {{ gameHint }}</span>
      </section>

      <section ref="terminalBody" class="terminal-body">
        <div v-for="item in feed" :key="item.id" class="terminal-line" :data-kind="item.kind">
          <time>[{{ item.time }}]</time>
          <span class="tag">{{ item.kind }}</span>
          <span class="text">{{ item.text }}</span>
        </div>
      </section>

      <footer class="terminal-footer">
        <div class="quick-row">
          <button v-for="item in quickCommands" :key="item.label" class="quick-btn" @click="useQuickCommand(item.value)">
            {{ item.label }}
          </button>
          <button class="quick-btn muted" @click="clearFeed">clear</button>
        </div>
        <div class="input-row">
          <input
            v-model="input"
            placeholder="input command"
            @keydown.enter.prevent="sendCommand()"
          />
          <button class="action-btn" @click="sendCommand()">send</button>
        </div>
      </footer>
    </div>
  </div>
</template>
