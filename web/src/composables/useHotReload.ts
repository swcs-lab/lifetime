import { onBeforeUnmount, onMounted } from 'vue'

/**
 * Opens a lightweight WebSocket to `/ws/hot-reload`.
 * Whenever `air` rebuilds & restarts the Go backend (emitting a new `boot_id`),
 * the client reloads automatically with the fresh embedded `web/dist`.
 */
export function useHotReload() {
  if (typeof window === 'undefined') return

  const host = window.location.hostname
  const isLocalhost = host === 'localhost' || host === '127.0.0.1' || host === '[::1]'
  if (!isLocalhost) return

  let socket: WebSocket | null = null
  let reconnectTimer: ReturnType<typeof setTimeout> | null = null
  let initialBootId: string | null = null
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
    }, 600)
  }

  function connect() {
    if (!active || socket) return
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const wsUrl = `${protocol}//${window.location.host}/ws/hot-reload`

    try {
      const ws = new WebSocket(wsUrl)
      socket = ws

      ws.onmessage = (event) => {
        try {
          const msg = JSON.parse(String(event.data)) as { type?: string; boot_id?: string }
          if (msg.type === 'hello' && msg.boot_id) {
            if (!initialBootId) {
              initialBootId = msg.boot_id
            } else if (msg.boot_id !== initialBootId) {
              disconnect()
              window.location.reload()
            }
          }
        } catch {
          // ignore non-JSON frames
        }
      }

      ws.onclose = () => {
        if (socket === ws) socket = null
        // Stop reconnecting if backend rejected the handshake (e.g. compiled binary / production).
        if (!initialBootId) {
          disconnect()
          return
        }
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
