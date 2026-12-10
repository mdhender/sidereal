import { Popover, PopoverButton, PopoverPanel } from '@headlessui/react';
import { QuestionMarkCircleIcon } from '@heroicons/react/16/solid';
import type { ReactNode } from 'react';

type HelpPopoverProps = {
    label: string;
    title: string;
    children: ReactNode;
};

export function HelpPopover({ label, title, children }: HelpPopoverProps) {
    return (
        <Popover className="relative inline-flex items-center">
            <PopoverButton
                aria-label={label}
                className="inline-flex items-center rounded-full text-zinc-400 transition hover:text-zinc-600 focus:outline-none focus-visible:ring-2 focus-visible:ring-zinc-500 dark:text-zinc-500 dark:hover:text-zinc-300"
            >
                <QuestionMarkCircleIcon className="size-4" />
            </PopoverButton>
            <PopoverPanel
                anchor="top start"
                className="z-50 mb-2 w-72 rounded-xl border border-zinc-200 bg-white p-3.5 text-xs/5 text-zinc-600 shadow-lg ring-1 ring-zinc-950/5 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-300 dark:ring-white/10"
            >
                <p className="font-semibold text-zinc-900 dark:text-white">{title}</p>
                <div className="mt-1">{children}</div>
            </PopoverPanel>
        </Popover>
    );
}
