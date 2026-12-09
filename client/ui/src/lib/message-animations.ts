import type { Variants } from "motion/react"

export const MESSAGE_ANIMATIONS = {
  "slide-up": {
    variants: {
      initial: { opacity: 0, y: 8 },
      animate: { opacity: 1, y: 0 },
    } satisfies Variants,
  },
} as const
