"use client";

import * as React from "react";
import { ArrowUpIcon, ChevronDownIcon, PlusIcon } from "lucide-react";

import { ModelSelect } from "@/components/model-select";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import {
  InputGroup,
  InputGroupAddon,
  InputGroupButton,
  InputGroupTextarea,
} from "@/components/ui/input-group";
import { modelProviders, type ModelProvider } from "@/lib/models";
import { cn } from "@/lib/utils";

const efforts = [
  { id: "low", name: "Low" },
  { id: "medium", name: "Medium" },
  { id: "high", name: "High" },
];

export type ChatInputSubmission = {
  text: string;
  model: string;
  effort: string;
};

export type ChatInputProps = {
  value: string;
  onValueChange: (value: string) => void;
  onSubmit?: (submission: ChatInputSubmission) => void;
  providers?: ModelProvider[];
  placeholder?: string;
  disabled?: boolean;
  autoFocus?: boolean;
  className?: string;
  ref?: React.Ref<HTMLTextAreaElement>;
};

export function ChatInput({
  value,
  onValueChange,
  onSubmit,
  providers = modelProviders,
  placeholder = "Ask me anything about your computer...",
  disabled = false,
  autoFocus = false,
  className,
  ref,
}: ChatInputProps) {
  const models = providers.flatMap((provider) => provider.models);
  const [model, setModel] = React.useState(models[0]?.id ?? "");
  const [effort, setEffort] = React.useState(efforts[1].id);
  const formRef = React.useRef<HTMLFormElement>(null);
  const currentEffort =
    efforts.find((item) => item.id === effort) ?? efforts[1];
  const canSend = !disabled && value.trim().length > 0;

  function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!canSend) {
      return;
    }

    onSubmit?.({ text: value, model, effort });
    onValueChange("");
  }

  return (
    <div className={cn("w-full", className)}>
      <form ref={formRef} onSubmit={handleSubmit}>
        <InputGroup className="rounded-2xl shadow-sm">
          <InputGroupTextarea
            ref={ref}
            value={value}
            onChange={(event) => onValueChange(event.target.value)}
            placeholder={placeholder}
            disabled={disabled}
            autoFocus={autoFocus}
            onKeyDown={(event) => {
              if (event.key === "Enter" && !event.shiftKey) {
                event.preventDefault();
                formRef.current?.requestSubmit();
              }
            }}
            className="min-h-28 p-4 text-base md:text-base"
          />
          <InputGroupAddon align="block-end" className="px-3 pb-3">
            <InputGroupButton
              type="button"
              size="icon-sm"
              variant="outline"
              className="rounded-full"
              disabled={disabled}
              aria-label="Attach"
            >
              <PlusIcon />
            </InputGroupButton>
            <ModelSelect
              providers={providers}
              value={model}
              onValueChange={setModel}
              disabled={disabled}
            />
            <DropdownMenu>
              <DropdownMenuTrigger
                render={
                  <InputGroupButton
                    size="sm"
                    variant="outline"
                    aria-label={`Effort: ${currentEffort.name}`}
                  >
                    <span className="text-muted-foreground">Effort</span>
                    {currentEffort.name}
                    <ChevronDownIcon />
                  </InputGroupButton>
                }
              />
              <DropdownMenuContent align="start" className="w-36">
                <DropdownMenuGroup>
                  <DropdownMenuLabel>Effort</DropdownMenuLabel>
                  <DropdownMenuRadioGroup
                    value={effort}
                    onValueChange={setEffort}
                  >
                    {efforts.map((item) => (
                      <DropdownMenuRadioItem
                        key={item.id}
                        value={item.id}
                        closeOnClick
                      >
                        {item.name}
                      </DropdownMenuRadioItem>
                    ))}
                  </DropdownMenuRadioGroup>
                </DropdownMenuGroup>
              </DropdownMenuContent>
            </DropdownMenu>
            <InputGroupButton
              type="submit"
              size="icon-sm"
              variant="default"
              className="rounded-full"
              disabled={!canSend}
              aria-label="Send"
            >
              <ArrowUpIcon />
            </InputGroupButton>
          </InputGroupAddon>
        </InputGroup>
      </form>
    </div>
  );
}
