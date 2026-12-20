import { useLayoutEffect, useRef, useState } from 'react'

export const useEqualCardHeight = (layoutKey: string) => {
  const containerRef = useRef<HTMLDivElement | null>(null)
  const [cardHeight, setCardHeight] = useState<number>()

  useLayoutEffect(() => {
    const container = containerRef.current
    if (!container) return

    let lastWidth = -1

    const measure = () => {
      const width = container.clientWidth
      if (width === lastWidth) return
      lastWidth = width

      const cards = Array.from(container.querySelectorAll<HTMLElement>('[data-site-card]'))
      cards.forEach((card) => {
        card.style.minHeight = '0px'
      })
      const nextHeight = cards.reduce((max, card) => Math.max(max, card.offsetHeight), 0)
      cards.forEach((card) => {
        card.style.minHeight = ''
      })
      setCardHeight(nextHeight > 0 ? nextHeight : undefined)
    }

    measure()
    if (typeof ResizeObserver === 'undefined') return
    const observer = new ResizeObserver(measure)
    observer.observe(container)
    return () => observer.disconnect()
  }, [layoutKey])

  return { containerRef, cardHeight }
}
