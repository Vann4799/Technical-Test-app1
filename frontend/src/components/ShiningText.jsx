import { motion } from 'motion/react'

export function ShiningText({ text }) {
  return (
    <motion.span
      className="inline-block bg-[linear-gradient(110deg,#71717a,35%,#111827,50%,#71717a,75%,#71717a)] bg-[length:200%_100%] bg-clip-text text-sm font-semibold text-transparent"
      initial={{ backgroundPosition: '200% 0' }}
      animate={{ backgroundPosition: '-200% 0' }}
      transition={{
        repeat: Infinity,
        duration: 2,
        ease: 'linear',
      }}
    >
      {text}
    </motion.span>
  )
}
