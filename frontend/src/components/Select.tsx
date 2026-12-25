import {
  useCallback,
  useEffect,
  useId,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
  type CSSProperties,
  type KeyboardEvent as ReactKeyboardEvent,
} from "react";
import { createPortal } from "react-dom";
import { Check, ChevronDown, Search, X, type LucideIcon } from "lucide-react";
import {
  filterSelectOptions,
  findByPrefix,
  initialActiveIndex,
  moveActiveIndex,
} from "../lib/select";

export interface SelectOption {
  value: string;
  label: string;
  count?: number;
  icon?: LucideIcon;
  disabled?: boolean;
}

interface SelectProps {
  value: string;
  options: SelectOption[];
  onChange: (value: string) => void;
  icon?: LucideIcon;
  /** Accessible name for the trigger and listbox. */
  ariaLabel?: string;
  placeholder?: string;
  /** When true and value !== "", the trigger switches to the active style and shows a clear button. */
  clearable?: boolean;
  clearLabel?: string;
  searchPlaceholder?: string;
  emptyText?: string;
  /** Defaults to true when there are more than 8 selectable options. */
  searchable?: boolean;
  /** "sm" for toolbars, "md" for forms. */
  size?: "sm" | "md";
  className?: string;
  popoverWidth?: number;
  disabled?: boolean;
}

interface PopoverPos {
  top?: number;
  bottom?: number;
  left: number;
  width: number;
}

export function Select({
  value,
  options,
  onChange,
  icon: Icon,
  ariaLabel,
  placeholder,
  clearable = false,
  clearLabel,
  searchPlaceholder,
  emptyText,
  searchable,
  size = "md",
  className,
  popoverWidth = 240,
  disabled = false,
}: SelectProps) {
  const compact = size === "sm";
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState("");
  const [active, setActive] = useState(-1);
  const [pos, setPos] = useState<PopoverPos | null>(null);

  const uid = useId().replace(/:/g, "");
  const listId = `${uid}-list`;
  const rootRef = useRef<HTMLDivElement>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const popRef = useRef<HTMLDivElement>(null);
  const listRef = useRef<HTMLDivElement>(null);
  const searchRef = useRef<HTMLInputElement>(null);
  const itemRefs = useRef<(HTMLButtonElement | null)[]>([]);
  const typeBuf = useRef("");
  const typeTimer = useRef<number | undefined>(undefined);

  const selectable = useMemo(() => options.filter((o) => o.value !== "").length, [options]);
  const searchableNow = searchable ?? selectable > 8;
  const visible = useMemo(() => filterSelectOptions(options, query), [options, query]);
  const selected = options.find((o) => o.value === value);
  const label = selected?.label ?? (value || placeholder || "—");
  const isActive = clearable && value !== "";
  const canClear = isActive && !disabled;
  const noMatch = query.trim() !== "" && !visible.some((o) => o.value !== "");
  const showEmpty = noMatch || visible.length === 0;
  const activeId =
    open && active >= 0 && active < visible.length ? `${listId}-opt-${active}` : undefined;

  useEffect(
    () => () => {
      window.clearTimeout(typeTimer.current);
    },
    []
  );

  const close = useCallback((restoreFocus: boolean) => {
    setOpen(false);
    setQuery("");
    if (restoreFocus) triggerRef.current?.focus({ preventScroll: true });
  }, []);

  const choose = (opt: SelectOption) => {
    if (opt.disabled) return;
    onChange(opt.value);
    close(true);
  };

  const clear = () => {
    onChange("");
    close(true);
  };

  /** Move focus to the next/previous control around the trigger, wrapping inside a dialog. */
  const focusSibling = (from: HTMLElement, backwards: boolean) => {
    const pop = popRef.current;
    const scope = (from.closest('[role="dialog"]') as HTMLElement | null) ?? document.body;
    const selector =
      'a[href], button:not([disabled]), input:not([disabled]), textarea:not([disabled]), select:not([disabled]), [tabindex]:not([tabindex="-1"])';
    const items = Array.from(scope.querySelectorAll<HTMLElement>(selector)).filter(
      (el) =>
        el === from ||
        (!pop?.contains(el) &&
          el.getClientRects().length > 0 &&
          getComputedStyle(el).visibility !== "hidden")
    );
    const idx = items.indexOf(from);
    if (idx < 0) return;
    const next = items[(idx + (backwards ? -1 : 1) + items.length) % items.length];
    if (next && next !== from) next.focus({ preventScroll: true });
  };

  const updatePos = useCallback(() => {
    const tr = triggerRef.current;
    if (!tr) return;
    const r = tr.getBoundingClientRect();
    const width = Math.max(r.width, popoverWidth);
    let left = r.left;
    if (left + width > window.innerWidth - 8) {
      left = Math.max(8, window.innerWidth - width - 8);
    }
    const height = popRef.current?.offsetHeight ?? 300;
    const spaceBelow = window.innerHeight - r.bottom - 8;
    const spaceAbove = r.top - 8;
    if (spaceBelow >= height || spaceBelow >= spaceAbove) {
      setPos({ top: r.bottom + 6, left, width });
    } else {
      setPos({ bottom: window.innerHeight - r.top + 6, left, width });
    }
  }, [popoverWidth]);

  useLayoutEffect(() => {
    if (!open) return;
    updatePos();
  }, [open, query, visible.length, searchableNow, updatePos]);

  useEffect(() => {
    if (!open) return;
    const initial = filterSelectOptions(options, "");
    setActive(initialActiveIndex(initial, "", value));
    const frame = requestAnimationFrame(() => {
      if (searchableNow) searchRef.current?.focus({ preventScroll: true });
      else listRef.current?.focus({ preventScroll: true });
    });
    return () => cancelAnimationFrame(frame);
    // Only reset the highlight and focus when the popover opens.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open]);

  useEffect(() => {
    if (!open) return;
    if (visible.length === 0) {
      if (active !== -1) setActive(-1);
    } else if (active >= visible.length) {
      setActive(visible.length - 1);
    } else if (active < 0 && !query.trim()) {
      setActive(initialActiveIndex(visible, "", value));
    }
  }, [open, active, visible, query, value]);

  useEffect(() => {
    if (!open || active < 0) return;
    itemRefs.current[active]?.scrollIntoView({ block: "nearest" });
  }, [open, active, visible]);

  useEffect(() => {
    if (!open) return;
    const onPointerDown = (e: PointerEvent) => {
      const target = e.target as Node | null;
      if (!target) return;
      if (rootRef.current?.contains(target) || popRef.current?.contains(target)) return;
      close(false);
    };
    const onScrollOrResize = () => updatePos();
    document.addEventListener("pointerdown", onPointerDown, true);
    window.addEventListener("resize", onScrollOrResize);
    window.addEventListener("scroll", onScrollOrResize, true);
    return () => {
      document.removeEventListener("pointerdown", onPointerDown, true);
      window.removeEventListener("resize", onScrollOrResize);
      window.removeEventListener("scroll", onScrollOrResize, true);
    };
  }, [open, close, updatePos]);

  const onTriggerClick = () => {
    if (disabled) return;
    if (open) close(true);
    else setOpen(true);
  };

  const onTriggerKeyDown = (e: ReactKeyboardEvent<HTMLButtonElement>) => {
    if (e.key === "ArrowDown" || e.key === "ArrowUp") {
      e.preventDefault();
      e.stopPropagation();
      if (!open) setOpen(true);
    } else if (e.key === "Enter" || e.key === " ") {
      // Let the button's native activation toggle the popover, but keep page-level
      // Enter shortcuts from also firing on the same keystroke.
      e.stopPropagation();
    } else if (canClear && (e.key === "Backspace" || e.key === "Delete")) {
      e.preventDefault();
      e.stopPropagation();
      clear();
    }
  };

  const onPopoverKeyDown = (e: ReactKeyboardEvent<HTMLDivElement>) => {
    const len = visible.length;
    const fromInput = e.target instanceof HTMLInputElement;
    if (e.key === "ArrowDown" || e.key === "ArrowUp") {
      e.preventDefault();
      e.stopPropagation();
      setActive((cur) => moveActiveIndex(cur, len, e.key === "ArrowDown" ? "down" : "up"));
      return;
    }
    if (!fromInput && (e.key === "Home" || e.key === "End")) {
      e.preventDefault();
      e.stopPropagation();
      setActive((cur) => moveActiveIndex(cur, len, e.key === "Home" ? "home" : "end"));
      return;
    }
    if (e.key === "Enter") {
      e.preventDefault();
      e.stopPropagation();
      const opt = visible[active];
      if (opt) choose(opt);
      return;
    }
    if (e.key === "Escape") {
      e.preventDefault();
      e.stopPropagation();
      close(true);
      return;
    }
    if (e.key === "Tab") {
      // Move focus ourselves so it lands on the control next to the trigger instead of
      // depending on where the browser sends Tab from a popover that is unmounting.
      e.preventDefault();
      e.stopPropagation();
      const trigger = triggerRef.current;
      close(false);
      if (trigger) focusSibling(trigger, e.shiftKey);
      return;
    }
    if (!fromInput && e.key.length === 1 && !e.metaKey && !e.ctrlKey && !e.altKey) {
      e.stopPropagation();
      typeBuf.current += e.key;
      window.clearTimeout(typeTimer.current);
      typeTimer.current = window.setTimeout(() => {
        typeBuf.current = "";
      }, 600);
      const idx = findByPrefix(visible, typeBuf.current, active);
      if (idx >= 0) setActive(idx);
    }
  };

  const rootCls = [
    "relative inline-grid h-8 grid-cols-[minmax(0,1fr)_auto] items-stretch rounded-lg border transition-colors",
    "focus-within:border-accent focus-within:ring-2 focus-within:ring-accent/20",
    isActive ? "bg-accent-soft" : open ? "bg-raised" : "bg-raised hover:bg-hover",
    open ? "border-accent ring-2 ring-accent/20" : isActive ? "border-accent/40" : "border-line",
    disabled ? "pointer-events-none opacity-50" : "",
    className ?? "",
  ].join(" ");

  const labelCls = [
    "min-w-0 flex-1 truncate",
    compact ? "max-w-[150px]" : "",
    isActive ? "font-medium text-accent" : clearable && value === "" ? "text-muted group-hover:text-ink" : "text-ink",
  ].join(" ");

  const posStyle: CSSProperties = pos
    ? { top: pos.top, bottom: pos.bottom, left: pos.left, width: pos.width }
    : { top: 0, left: 0, width: popoverWidth, visibility: "hidden" };

  return (
    <div ref={rootRef} className={rootCls}>
      <button
        ref={triggerRef}
        type="button"
        disabled={disabled}
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-controls={open ? listId : undefined}
        aria-label={ariaLabel ? `${ariaLabel}: ${label}` : undefined}
        onClick={onTriggerClick}
        onKeyDown={onTriggerKeyDown}
        className={`group flex min-w-0 items-center gap-1.5 rounded-lg pl-2.5 text-left outline-none ${
          canClear ? "pr-1" : "pr-2"
        } ${compact ? "text-[12px]" : "text-[13px]"}`}
      >
        {Icon && (
          <Icon
            size={compact ? 13 : 14}
            className={`shrink-0 transition-colors ${
              isActive ? "text-accent" : "text-muted group-hover:text-ink"
            }`}
          />
        )}
        <span className={labelCls}>{label}</span>
        <ChevronDown
          size={compact ? 13 : 14}
          className={`shrink-0 transition-transform duration-150 ${open ? "rotate-180" : ""} ${
            isActive ? "text-accent/80" : "text-muted"
          }`}
        />
      </button>
      {canClear && (
        <button
          type="button"
          aria-label={clearLabel}
          title={clearLabel}
          onClick={clear}
          onKeyDown={(e) => {
            if (e.key === "Enter" || e.key === " ") e.stopPropagation();
          }}
          className="my-auto mr-1 flex h-5 w-5 shrink-0 items-center justify-center self-center rounded-md text-accent/70 transition-colors hover:bg-accent/15 hover:text-accent focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent/30"
        >
          <X size={12} strokeWidth={2.25} />
        </button>
      )}
      {open &&
        createPortal(
          <div
            ref={popRef}
            onKeyDown={onPopoverKeyDown}
            onBlur={(e) => {
              const next = e.relatedTarget;
              if (!(next instanceof Node)) return;
              if (popRef.current?.contains(next) || rootRef.current?.contains(next)) return;
              close(false);
            }}
            style={posStyle}
            className="fixed z-[80] rounded-xl border border-line bg-raised p-1 shadow-[0_16px_40px_rgba(24,18,10,0.18)]"
          >
            {searchableNow && (
              <div className="mb-1 flex h-8 items-center gap-1.5 rounded-lg border border-line bg-paper px-2 transition-colors focus-within:border-accent">
                <Search size={12} className="shrink-0 text-faint" />
                <input
                  ref={searchRef}
                  value={query}
                  onChange={(e) => {
                    const nextQuery = e.target.value;
                    setQuery(nextQuery);
                    setActive(
                      initialActiveIndex(
                        filterSelectOptions(options, nextQuery),
                        nextQuery,
                        value
                      )
                    );
                  }}
                  placeholder={searchPlaceholder}
                  aria-label={searchPlaceholder ?? ariaLabel}
                  aria-controls={listId}
                  aria-activedescendant={activeId}
                  className="h-full w-full min-w-0 bg-transparent text-[12px] text-ink outline-none placeholder:text-faint"
                />
              </div>
            )}
            <div
              ref={listRef}
              id={listId}
              role="listbox"
              tabIndex={-1}
              aria-label={ariaLabel}
              aria-activedescendant={activeId}
              className="max-h-[280px] overflow-y-auto p-1 outline-none"
            >
              {visible.map((opt, i) => {
                const isSelected = opt.value === value;
                const highlighted = i === active;
                const pinned = opt.value === "" && visible.length > 1;
                const OptIcon = opt.icon;
                return (
                  <button
                    key={opt.value}
                    ref={(el) => {
                      itemRefs.current[i] = el;
                    }}
                    type="button"
                    role="option"
                    id={`${listId}-opt-${i}`}
                    aria-selected={isSelected}
                    disabled={opt.disabled}
                    tabIndex={-1}
                    onMouseDown={(e) => e.preventDefault()}
                    onMouseMove={() => {
                      if (active !== i) setActive(i);
                    }}
                    onClick={() => choose(opt)}
                    className={`flex h-8 w-full items-center gap-2 rounded-lg px-2 text-left text-[12.5px] transition-colors ${
                      isSelected
                        ? "bg-accent-soft font-medium text-accent"
                        : highlighted
                          ? "bg-hover text-ink"
                          : pinned
                            ? "bg-raised text-ink"
                            : "text-ink"
                    } ${
                      pinned
                        ? "sticky top-0 z-10 after:pointer-events-none after:absolute after:inset-x-2 after:-bottom-px after:h-px after:bg-line"
                        : ""
                    } ${opt.disabled ? "opacity-40" : ""}`}
                  >
                    {OptIcon && (
                      <OptIcon
                        size={13}
                        className={`shrink-0 ${isSelected ? "text-accent" : "text-muted"}`}
                      />
                    )}
                    <span className="min-w-0 flex-1 truncate">{opt.label}</span>
                    {opt.count !== undefined && (
                      <span
                        className={`shrink-0 text-[11px] tabular-nums ${
                          isSelected ? "text-accent/70" : "text-faint"
                        }`}
                      >
                        {opt.count}
                      </span>
                    )}
                    <span className="flex w-[13px] shrink-0 justify-center">
                      {isSelected && <Check size={13} className="text-accent" />}
                    </span>
                  </button>
                );
              })}
              {showEmpty && (
                <div className="px-2 py-5 text-center text-[12px] text-faint">
                  {emptyText ?? "—"}
                </div>
              )}
            </div>
          </div>,
          document.body
        )}
    </div>
  );
}
