"use client"

import * as React from "react"

import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from "@/components/ui/collapsible"
import { cn } from "@/lib/utils"

function Trace({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="trace"
      className={cn("flex flex-col gap-1 text-sm", className)}
      {...props}
    />
  )
}

function TraceCollapsible(props: React.ComponentProps<typeof Collapsible>) {
  return <Collapsible data-slot="trace-collapsible" {...props} />
}

function TraceCollapsibleTrigger(
  props: React.ComponentProps<typeof CollapsibleTrigger>,
) {
  return <CollapsibleTrigger data-slot="trace-trigger" {...props} />
}

function TraceCollapsibleContent({
  className,
  ...props
}: React.ComponentProps<typeof CollapsibleContent>) {
  return (
    <CollapsibleContent
      data-slot="trace-content"
      className={cn("px-8 py-2 text-xs text-muted-foreground", className)}
      {...props}
    />
  )
}

function TraceLine({
  status,
  className,
  ...props
}: React.ComponentProps<"div"> & { status?: string }) {
  return (
    <div
      data-slot="trace-line"
      data-status={status}
      className={cn("flex items-center gap-2 py-1", className)}
      {...props}
    />
  )
}

function TraceIcon({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="trace-icon"
      className={cn("flex size-4 items-center justify-center", className)}
      {...props}
    />
  )
}

function TraceTitle({ className, ...props }: React.ComponentProps<"span">) {
  return (
    <span data-slot="trace-title" className={cn("truncate", className)} {...props} />
  )
}

export {
  Trace,
  TraceCollapsible,
  TraceCollapsibleContent,
  TraceCollapsibleTrigger,
  TraceIcon,
  TraceLine,
  TraceTitle,
}
