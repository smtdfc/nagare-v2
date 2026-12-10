import { useRef, useState } from "react";

import { Input } from "@/components/ui/input";

type RenameTitleInputProps = {
  initialTitle: string;
  disabled?: boolean;
  className?: string;
  ariaLabel?: string;
  onCommit: (title: string) => void;
  onCancel: () => void;
};

export function RenameTitleInput({
  initialTitle,
  disabled,
  className,
  ariaLabel,
  onCommit,
  onCancel,
}: RenameTitleInputProps) {
  const [draft, setDraft] = useState(initialTitle);
  const finishedRef = useRef(false);

  const finish = (commit: boolean) => {
    if (finishedRef.current) return;
    finishedRef.current = true;
    if (commit) {
      onCommit(draft.trim());
    } else {
      onCancel();
    }
  };

  return (
    <Input
      value={draft}
      disabled={disabled}
      autoFocus
      className={className}
      onFocus={(event) => event.currentTarget.select()}
      onChange={(event) => setDraft(event.target.value)}
      onKeyDown={(event) => {
        if (event.key === "Enter") {
          finish(true);
        } else if (event.key === "Escape") {
          finish(false);
        }
      }}
      onBlur={() => finish(true)}
      aria-label={ariaLabel}
    />
  );
}
