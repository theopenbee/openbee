import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from "react"
import { useQueryClient } from "@tanstack/react-query"
import { ensureFreshToken, tokenParam } from "@/lib/auth"
import {
  CONVERSATIONS_KEY,
  ingestChatEvent,
  isPhaseOnly,
  notifyHandlers,
  reconnectDelay,
  resyncCaches,
  retryFeedback,
  type ChatEvent,
  type ChatEventHandler,
  type RetryState,
} from "@/lib/chat-events"
import { BEE_CONVERSATION } from "@/lib/conversations"
import { config } from "@/lib/config"
import type { ConversationId, ConversationSummary } from "@/lib/types"

interface ActiveConversation {
  beeBusy: boolean
  setBeeBusy: (busy: boolean) => void
  active: ConversationId | null
  setActive: (id: ConversationId | null) => void
}

interface Connection {
  online: boolean
  retry: RetryState
  reconnect: () => void
}

type Subscribe = (handler: ChatEventHandler) => () => void

const SubscribeContext = createContext<Subscribe | null>(null)
const ActiveConversationContext = createContext<ActiveConversation | null>(null)
const ConnectionContext = createContext<Connection | null>(null)

const OFFLINE_GRACE_MS = 4000

function parseEvent(data: string): ChatEvent | null {
  try {
    const event = JSON.parse(data)
    return event && typeof event.seq === "number" ? event : null
  } catch {
    return null
  }
}

export function ChatEventsProvider({ children }: { children: ReactNode }) {
  const queryClient = useQueryClient()
  const handlersRef = useRef(new Set<ChatEventHandler>())
  const activeRef = useRef<ConversationId | null>(null)
  const [active, setActiveState] = useState<ConversationId | null>(null)
  const [beeBusy, setBeeBusy] = useState(false)
  const [online, setOnline] = useState(true)
  const [retry, setRetry] = useState<RetryState>("idle")
  const reconnectRef = useRef<() => void>(() => {})

  const subscribe = useCallback<Subscribe>((handler) => {
    handlersRef.current.add(handler)
    return () => {
      handlersRef.current.delete(handler)
    }
  }, [])

  const setActive = useCallback((id: ConversationId | null) => {
    activeRef.current = id
    setActiveState(id)
  }, [])

  const activeValue = useMemo(() => ({ active, setActive, beeBusy, setBeeBusy }), [active, setActive, beeBusy])

  const reconnect = useCallback(() => reconnectRef.current(), [])
  const connectionValue = useMemo(() => ({ online, retry, reconnect }), [online, retry, reconnect])

  useEffect(() => {
    let source: EventSource | undefined
    let reconnectTimer: ReturnType<typeof setTimeout> | undefined
    let offlineTimer: ReturnType<typeof setTimeout> | undefined
    let opening = false
    let stopped = false
    let attempts = 0
    let lastSeq: number | null = null
    const feedback = retryFeedback(setRetry)

    const resync = () => {
      lastSeq = null
      setBeeBusy(false)
      resyncCaches(queryClient)
      for (const handler of handlersRef.current) handler.onResync?.()
    }

    const handle = (event: ChatEvent) => {
      const phaseOnly =
        event.type === "task" && isPhaseOnly(queryClient.getQueryData<ConversationSummary[]>(CONVERSATIONS_KEY), event)
      lastSeq = ingestChatEvent(
        queryClient,
        event,
        lastSeq,
        { active: activeRef.current, visible: document.visibilityState === "visible" },
        resync,
      )
      const reply = event.type === "message" && event.message.sender.type !== "user" && event.message.kind !== "reset"
      if (phaseOnly) return
      if ((event.type === "task" || reply) && event.conversation_id === BEE_CONVERSATION) setBeeBusy(false)
      notifyHandlers(handlersRef.current, event)
    }

    const markOnline = () => {
      clearTimeout(offlineTimer)
      offlineTimer = undefined
      setOnline(true)
    }

    const markLost = () => {
      if (offlineTimer !== undefined) return
      offlineTimer = setTimeout(() => setOnline(false), OFFLINE_GRACE_MS)
    }

    const open = () => {
      if (opening) return
      opening = true
      const start = () => {
        opening = false
        connect()
      }
      ensureFreshToken().then(start, start)
    }

    const connect = () => {
      if (stopped) return
      const es = new EventSource(`${config.apiUrl}/local/stream${tokenParam()}`)
      source = es

      es.onopen = () => {
        attempts = 0
        feedback.reset()
        markOnline()
        resync()
      }

      es.onmessage = (message) => {
        const event = parseEvent(message.data)
        if (event) handle(event)
      }

      es.onerror = () => {
        es.close()
        clearTimeout(reconnectTimer)
        attempts += 1
        feedback.failed()
        markLost()
        reconnectTimer = setTimeout(open, reconnectDelay(attempts))
      }
    }

    const retryNow = () => {
      if (stopped || opening || source?.readyState !== EventSource.CLOSED) return
      clearTimeout(reconnectTimer)
      open()
    }

    reconnectRef.current = () => {
      if (stopped) return
      feedback.start()
      retryNow()
    }
    window.addEventListener("online", retryNow)
    window.addEventListener("focus", retryNow)
    open()

    return () => {
      stopped = true
      reconnectRef.current = () => {}
      window.removeEventListener("online", retryNow)
      window.removeEventListener("focus", retryNow)
      clearTimeout(reconnectTimer)
      clearTimeout(offlineTimer)
      feedback.reset()
      source?.close()
    }
  }, [queryClient])

  return (
    <SubscribeContext.Provider value={subscribe}>
      <ActiveConversationContext.Provider value={activeValue}>
        <ConnectionContext.Provider value={connectionValue}>{children}</ConnectionContext.Provider>
      </ActiveConversationContext.Provider>
    </SubscribeContext.Provider>
  )
}

export function useChatEventSubscription(handler: ChatEventHandler) {
  const subscribe = useContext(SubscribeContext)
  if (!subscribe) throw new Error("useChatEventSubscription must be used within ChatEventsProvider")
  const handlerRef = useRef(handler)

  useEffect(() => {
    handlerRef.current = handler
  })

  useEffect(
    () =>
      subscribe({
        onMessage: (conversationId, message) => handlerRef.current.onMessage?.(conversationId, message),
        onMessageUpdate: (conversationId, message) => handlerRef.current.onMessageUpdate?.(conversationId, message),
        onTask: (event) => handlerRef.current.onTask?.(event),
        onResync: () => handlerRef.current.onResync?.(),
      }),
    [subscribe],
  )
}

export function useActiveConversation(): ActiveConversation {
  const value = useContext(ActiveConversationContext)
  if (!value) throw new Error("useActiveConversation must be used within ChatEventsProvider")
  return value
}

export function useConnection(): Connection {
  const value = useContext(ConnectionContext)
  if (!value) throw new Error("useConnection must be used within ChatEventsProvider")
  return value
}
