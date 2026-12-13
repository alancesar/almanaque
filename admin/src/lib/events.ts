import { useEffect, useRef } from 'react'

import { getMe } from '@/lib/api'

// What the API reports as changed: a job run or one of its steps, or the state
// of a stadium photo. The event carries no data, the page reads it again.
export type AdminTopic = 'job' | 'photos'

const STREAM_URL = '/api/admin/events'
const RETRY_MS = 5000

type Listener = (topic: AdminTopic | 'resync') => void

const listeners = new Set<Listener>()

let source: EventSource | null = null
let retryTimer: number | undefined
let opened = false

function emit(topic: AdminTopic | 'resync') {
  listeners.forEach((listener) => listener(topic))
}

function disconnect() {
  window.clearTimeout(retryTimer)
  source?.close()
  source = null
  opened = false
}

function connect() {
  const stream = new EventSource(STREAM_URL)
  source = stream

  stream.addEventListener('changed', (event) => {
    const { topic } = JSON.parse((event as MessageEvent<string>).data) as { topic: AdminTopic }
    emit(topic)
  })

  stream.onopen = () => {
    // Changes made while the stream was down are lost: read everything again.
    // The first open is skipped, the pages have just loaded.
    if (opened) emit('resync')
    opened = true
  }

  stream.onerror = () => {
    // The browser reconnects by itself after a dropped connection. After an error
    // response (the session ended, a proxy refusing the stream) it gives up and
    // the stream is closed: check the session (which sends the browser to the
    // login when it is over) and open the stream again.
    if (stream.readyState !== EventSource.CLOSED) return

    stream.close()
    source = null
    retryTimer = window.setTimeout(reconnect, RETRY_MS)
  }
}

function reconnect() {
  if (listeners.size === 0) return

  getMe()
    .then(() => {
      if (listeners.size > 0 && !source) connect()
    })
    .catch(() => {
      retryTimer = window.setTimeout(reconnect, RETRY_MS)
    })
}

// useAdminEvents calls onChange whenever one of topics changes on the server, and
// after the stream comes back from an outage. All the pages share one stream.
export function useAdminEvents(topics: AdminTopic[], onChange: () => void) {
  const handler = useRef(onChange)
  useEffect(() => {
    handler.current = onChange
  })

  const key = topics.join(',')

  useEffect(() => {
    const wanted = key.split(',')
    const listener: Listener = (topic) => {
      if (topic === 'resync' || wanted.includes(topic)) handler.current()
    }

    listeners.add(listener)
    if (!source) {
      window.clearTimeout(retryTimer)
      connect()
    }

    return () => {
      listeners.delete(listener)
      if (listeners.size === 0) disconnect()
    }
  }, [key])
}
