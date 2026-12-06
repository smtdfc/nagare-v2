import { useRef, useState } from "react";

import { ChatInput } from "@/components/chat-input";
import { createFileRoute } from "@tanstack/react-router";
import SuggestionPrompt from "@/components/suggestion-prompt";
import { SidebarTrigger } from "@/components/ui/sidebar";
import { modelProviders } from "@/lib/models";

export const Route = createFileRoute("/(dashboard)/")({
  component: Home,
});

function Home() {
  const [prompt, setPrompt] = useState("");
  const inputRef = useRef<HTMLTextAreaElement>(null);

  return (
    <main className="relative flex min-h-svh items-center justify-center overflow-hidden px-6 py-16">
      <SidebarTrigger className="absolute top-3 left-3" />
      <div
        aria-hidden
        className="pointer-events-none absolute inset-0 -z-10 bg-[radial-gradient(60%_50%_at_50%_0%,var(--color-muted),transparent_70%)]"
      />

      <div className="w-full max-w-2xl text-center">
        <h1 className="mt-4 text-4xl font-semibold tracking-tight text-balance sm:text-5xl">
          How can I help you today?
        </h1>

        <p className="mx-auto mt-4 max-w-xl text-sm text-balance text-muted-foreground sm:text-base">
          Ask me to find files, summarize documents, draft messages, or take
          care of everyday tasks on your computer.
        </p>

        <div className="mt-8">
          <SuggestionPrompt
            isShow={prompt.trim() === ""}
            onSelect={(text) => {
              setPrompt(text);
              inputRef.current?.focus();
            }}
          />
          <ChatInput
            ref={inputRef}
            value={prompt}
            onValueChange={setPrompt}
            providers={modelProviders}
          />
        </div>
      </div>
    </main>
  );
}
