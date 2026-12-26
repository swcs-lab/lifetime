import { onBeforeUnmount, onMounted } from 'vue'

/**
 * Connects to `/ws/status` and invokes `onUpdate` whenever the backend
 * broadcasts a realtime server probe result or UP/DOWN transition.
 */
export function useStatusSocket(onUpdate: () => void) {
  if (typeof window === 'undefined') return

  let socket: WebSocket | null = null
  let reconnectTimer: ReturnType<typeof setTimeout> | null = null
  let active = true

  function clearReconnectTimer() {
    if (reconnectTimer) {
      clearTimeout(reconnectTimer)
      reconnectTimer = null
    }
  }

  function disconnect() {
    active = false
    clearReconnectTimer()
    if (socket) {
      socket.onclose = null
      socket.onerror = null
      socket.onmessage = null
      socket.close()
      socket = null
    }
  }

  function scheduleReconnect() {
    if (!active || reconnectTimer) return
    reconnectTimer = setTimeout(() => {
      reconnectTimer = null
      if (active) connect()
    }, 2000)
  }

  function connect() {
    if (!active || socket) return
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const wsUrl = `${protocol}//${window.location.host}/ws/status`

    try {
      const ws = new WebSocket(wsUrl)
      socket = ws

      ws.onmessage = (event) => {
        try {
          const msg = JSON.parse(String(event.data)) as { type?: string }
          if (msg.type === 'status_update') {
            onUpdate()
          }
        } catch {
          // ignore malformed frames
        }
      }

      ws.onclose = () => {
        if (socket === ws) socket = null
        scheduleReconnect()
      }

      ws.onerror = () => {
        ws.close()
      }
    } catch {
      scheduleReconnect()
    }
  }

  onMounted(() => {
    connect()
  })

  onBeforeUnmount(() => {
    disconnect()
  })
}
