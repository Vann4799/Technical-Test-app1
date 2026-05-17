import * as Tooltip from '@radix-ui/react-tooltip'
import { createContext, useContext, useEffect, useRef, useState } from 'react'

const PromptInputContext = createContext({
  isLoading: false,
  value: '',
  setValue: () => {},
  maxHeight: 240,
  onSubmit: undefined,
  disabled: false,
})

function usePromptInput() {
  const context = useContext(PromptInputContext)
  if (!context) throw new Error('usePromptInput must be used within a PromptInput')
  return context
}

export function PromptInput({
  className = '',
  isLoading = false,
  maxHeight = 240,
  value,
  onValueChange,
  onSubmit,
  disabled = false,
  children,
}) {
  const [internalValue, setInternalValue] = useState(value || '')

  function handleChange(newValue) {
    setInternalValue(newValue)
    onValueChange?.(newValue)
  }

  return (
    <Tooltip.Provider delayDuration={220}>
      <PromptInputContext.Provider
        value={{
          isLoading,
          value: value ?? internalValue,
          setValue: onValueChange ?? handleChange,
          maxHeight,
          onSubmit,
          disabled,
        }}
      >
        <div
          className={[
            'rounded-3xl border border-zinc-200 bg-white p-2 shadow-lg shadow-zinc-950/[0.06]',
            'focus-within:border-zinc-400 focus-within:ring-4 focus-within:ring-zinc-200/60',
            className,
          ].join(' ')}
        >
          {children}
        </div>
      </PromptInputContext.Provider>
    </Tooltip.Provider>
  )
}

export function PromptInputTextarea({ className = '', onKeyDown, disableAutosize = false, ...props }) {
  const { value, setValue, maxHeight, onSubmit, disabled } = usePromptInput()
  const textareaRef = useRef(null)

  useEffect(() => {
    if (disableAutosize || !textareaRef.current) return
    textareaRef.current.style.height = 'auto'
    const nextHeight =
      typeof maxHeight === 'number'
        ? `${Math.min(textareaRef.current.scrollHeight, maxHeight)}px`
        : `min(${textareaRef.current.scrollHeight}px, ${maxHeight})`
    textareaRef.current.style.height = nextHeight
  }, [value, maxHeight, disableAutosize])

  function handleKeyDown(event) {
    if (event.key === 'Enter' && !event.shiftKey) {
      event.preventDefault()
      onSubmit?.()
    }
    onKeyDown?.(event)
  }

  return (
    <textarea
      ref={textareaRef}
      value={value}
      onChange={(event) => setValue(event.target.value)}
      onKeyDown={handleKeyDown}
      rows={1}
      disabled={disabled}
      className={[
        'min-h-11 w-full resize-none border-0 bg-transparent px-3 py-3 text-sm font-medium leading-6 text-zinc-950 outline-none',
        'placeholder:text-zinc-400 disabled:cursor-not-allowed disabled:opacity-70',
        className,
      ].join(' ')}
      {...props}
    />
  )
}

export function PromptInputActions({ children, className = '', ...props }) {
  return (
    <div className={['flex items-center gap-2', className].join(' ')} {...props}>
      {children}
    </div>
  )
}

export function PromptInputAction({ tooltip, children, side = 'top', className = '', ...props }) {
  const { disabled } = usePromptInput()

  return (
    <Tooltip.Root {...props}>
      <Tooltip.Trigger asChild disabled={disabled}>
        {children}
      </Tooltip.Trigger>
      <Tooltip.Portal>
        <Tooltip.Content
          side={side}
          sideOffset={8}
          className={[
            'z-50 rounded-lg border border-zinc-200 bg-white px-3 py-1.5 text-xs font-semibold text-zinc-700 shadow-xl shadow-zinc-950/10',
            className,
          ].join(' ')}
        >
          {tooltip}
          <Tooltip.Arrow className="fill-white" />
        </Tooltip.Content>
      </Tooltip.Portal>
    </Tooltip.Root>
  )
}
