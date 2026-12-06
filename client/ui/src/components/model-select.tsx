"use client";

import { ChevronDownIcon } from "lucide-react";

import { InputGroupButton } from "@/components/ui/input-group";
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover";
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import type { ModelProvider } from "@/lib/models";
import { cn } from "@/lib/utils";

export type ModelSelectProps = {
  providers: ModelProvider[];
  value: string;
  onValueChange: (value: string) => void;
  disabled?: boolean;
  className?: string;
};

export function ModelSelect({
  providers,
  value,
  onValueChange,
  disabled = false,
  className,
}: ModelSelectProps) {
  const currentProvider =
    providers.find((provider) =>
      provider.models.some((model) => model.id === value),
    ) ?? providers[0];
  const currentModel =
    currentProvider?.models.find((model) => model.id === value) ??
    currentProvider?.models[0];

  const providerItems = providers.map((provider) => ({
    label: provider.name,
    value: provider.name,
  }));
  const modelItems = (currentProvider?.models ?? []).map((model) => ({
    label: model.name,
    value: model.id,
  }));

  return (
    <Popover>
      <PopoverTrigger
        render={
          <InputGroupButton
            type="button"
            size="sm"
            variant="outline"
            aria-label={`Model: ${currentModel?.name ?? "Select model"}`}
            disabled={disabled}
            className={cn("ml-auto", className)}
          >
            {currentModel?.name ?? "Select model"}
            <ChevronDownIcon />
          </InputGroupButton>
        }
      />
      <PopoverContent align="end" className="w-64 gap-3">
        <div className="flex flex-col gap-1.5">
          <span className="text-xs font-medium text-muted-foreground">
            Provider
          </span>
          <Select
            items={providerItems}
            value={currentProvider?.name ?? null}
            disabled={disabled}
            onValueChange={(name) => {
              if (!name) {
                return;
              }

              const provider = providers.find((item) => item.name === name);
              const firstModel = provider?.models[0];
              if (firstModel) {
                onValueChange(firstModel.id);
              }
            }}
          >
            <SelectTrigger className="w-full">
              <SelectValue placeholder="Select provider" />
            </SelectTrigger>
            <SelectContent>
              <SelectGroup>
                {providerItems.map((item) => (
                  <SelectItem key={item.value} value={item.value}>
                    {item.label}
                  </SelectItem>
                ))}
              </SelectGroup>
            </SelectContent>
          </Select>
        </div>

        <div className="flex flex-col gap-1.5">
          <span className="text-xs font-medium text-muted-foreground">
            Model
          </span>
          <Select
            items={modelItems}
            value={currentModel?.id ?? null}
            disabled={
              disabled || !currentProvider || currentProvider.models.length === 0
            }
            onValueChange={(modelId) => {
              if (modelId) {
                onValueChange(modelId);
              }
            }}
          >
            <SelectTrigger className="w-full">
              <SelectValue placeholder="Select model" />
            </SelectTrigger>
            <SelectContent>
              <SelectGroup>
                {modelItems.map((item) => (
                  <SelectItem key={item.value} value={item.value}>
                    {item.label}
                  </SelectItem>
                ))}
              </SelectGroup>
            </SelectContent>
          </Select>
        </div>
      </PopoverContent>
    </Popover>
  );
}
