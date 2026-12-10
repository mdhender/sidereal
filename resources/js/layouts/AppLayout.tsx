import {
    ArchiveBoxIcon,
    ArrowRightEndOnRectangleIcon,
    ArrowRightStartOnRectangleIcon,
    ChevronUpIcon,
    ClipboardDocumentListIcon,
    Cog6ToothIcon,
    EnvelopeIcon,
    GlobeAltIcon,
    HomeIcon,
    InformationCircleIcon,
    KeyIcon,
    QueueListIcon,
    RocketLaunchIcon,
    ShieldCheckIcon,
    Squares2X2Icon,
    UsersIcon,
} from '@heroicons/react/16/solid';
import { router, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { Avatar } from '@/components/catalyst/avatar';
import { Button } from '@/components/catalyst/button';
import {
    Dropdown,
    DropdownButton,
    DropdownDivider,
    DropdownHeader,
    DropdownItem,
    DropdownLabel,
    DropdownMenu,
} from '@/components/catalyst/dropdown';
import { Heading } from '@/components/catalyst/heading';
import { Navbar, NavbarItem, NavbarSection, NavbarSpacer } from '@/components/catalyst/navbar';
import {
    Sidebar,
    SidebarBody,
    SidebarFooter,
    SidebarHeader,
    SidebarHeading,
    SidebarItem,
    SidebarLabel,
    SidebarSection,
    SidebarSpacer,
} from '@/components/catalyst/sidebar';
import { SidebarLayout } from '@/components/catalyst/sidebar-layout';
import { formatRole, type SharedProps } from '@/types';

type AppLayoutProps = {
    title?: string;
    children: ReactNode;
};

function userInitials(name: string): string {
    const parts = name.trim().split(/\s+/).filter(Boolean);
    if (parts.length === 0) {
        return '?';
    }
    if (parts.length === 1) {
        return parts[0].slice(0, 2).toUpperCase();
    }
    return `${parts[0][0]}${parts[parts.length - 1][0]}`.toUpperCase();
}

export default function AppLayout({ title, children }: AppLayoutProps) {
    const page = usePage<SharedProps>();
    const { name, auth } = page.props;
    const toast = page.flash?.toast;
    const pathname = page.url.split('?')[0];

    const appName = name && name !== 'Laravel' ? name : 'Sidereal Dominion';
    const initials = auth.user ? userInitials(auth.user.name) : '';

    return (
        <SidebarLayout
            navbar={
                <Navbar>
                    <NavbarSpacer />
                    <NavbarSection>
                        {auth.user ? (
                            <Dropdown>
                                <DropdownButton as={NavbarItem} aria-label="Account menu">
                                    <Avatar
                                        initials={initials}
                                        square
                                        className="bg-zinc-900 text-white dark:bg-white dark:text-zinc-900"
                                    />
                                </DropdownButton>
                                <DropdownMenu className="min-w-64" anchor="bottom end">
                                    <DropdownHeader>
                                        <div className="pr-6">
                                            <div className="truncate text-sm/6 font-medium text-zinc-900 dark:text-white">
                                                {auth.user.name}
                                            </div>
                                            <div className="truncate text-xs text-zinc-500 dark:text-zinc-400">
                                                {formatRole(auth.user.role)}
                                            </div>
                                        </div>
                                    </DropdownHeader>
                                    <DropdownDivider />
                                    <DropdownItem onClick={() => router.post('/logout')}>
                                        <ArrowRightStartOnRectangleIcon />
                                        <DropdownLabel>Log out</DropdownLabel>
                                    </DropdownItem>
                                </DropdownMenu>
                            </Dropdown>
                        ) : (
                            <NavbarItem href="/login">
                                <ArrowRightEndOnRectangleIcon />
                                <span>Sign in</span>
                            </NavbarItem>
                        )}
                    </NavbarSection>
                </Navbar>
            }
            sidebar={
                <Sidebar>
                    <SidebarHeader>
                        <SidebarItem href="/">
                            <img src="/favicon.svg" alt="" data-slot="avatar" className="shrink-0" />
                            <SidebarLabel>{appName}</SidebarLabel>
                        </SidebarItem>
                    </SidebarHeader>

                    <SidebarBody>
                        <SidebarSection>
                            <SidebarItem href="/" current={pathname === '/'}>
                                <HomeIcon />
                                <SidebarLabel>Home</SidebarLabel>
                            </SidebarItem>
                            {auth.user && (
                                <>
                                    <SidebarItem href="/dashboard" current={pathname === '/dashboard'}>
                                        <RocketLaunchIcon />
                                        <SidebarLabel>Dashboard</SidebarLabel>
                                    </SidebarItem>
                                    <SidebarItem
                                        href="/games"
                                        current={pathname === '/games' || pathname.startsWith('/games/')}
                                    >
                                        <GlobeAltIcon />
                                        <SidebarLabel>Games</SidebarLabel>
                                    </SidebarItem>
                                </>
                            )}
                            <SidebarItem href="/about" current={pathname === '/about'}>
                                <InformationCircleIcon />
                                <SidebarLabel>About</SidebarLabel>
                            </SidebarItem>
                        </SidebarSection>

                        {auth.can.manageApp && (
                            <SidebarSection>
                                <SidebarHeading>Administration</SidebarHeading>
                                <SidebarItem href="/admin" current={pathname === '/admin'}>
                                    <Squares2X2Icon />
                                    <SidebarLabel>Overview</SidebarLabel>
                                </SidebarItem>
                                <SidebarItem href="/admin/users" current={pathname.startsWith('/admin/users')}>
                                    <UsersIcon />
                                    <SidebarLabel>Accounts</SidebarLabel>
                                </SidebarItem>
                                <SidebarItem
                                    href="/admin/invitations"
                                    current={pathname.startsWith('/admin/invitations')}
                                >
                                    <EnvelopeIcon />
                                    <SidebarLabel>Invitations</SidebarLabel>
                                </SidebarItem>
                                <SidebarItem disabled className="pointer-events-none opacity-50">
                                    <ShieldCheckIcon />
                                    <SidebarLabel>Gamemasters</SidebarLabel>
                                </SidebarItem>
                                <SidebarItem disabled className="pointer-events-none opacity-50">
                                    <KeyIcon />
                                    <SidebarLabel>Password recovery</SidebarLabel>
                                </SidebarItem>
                                <SidebarItem disabled className="pointer-events-none opacity-50">
                                    <QueueListIcon />
                                    <SidebarLabel>Jobs</SidebarLabel>
                                </SidebarItem>
                                <SidebarItem disabled className="pointer-events-none opacity-50">
                                    <ArchiveBoxIcon />
                                    <SidebarLabel>Backups</SidebarLabel>
                                </SidebarItem>
                                <SidebarItem disabled className="pointer-events-none opacity-50">
                                    <ClipboardDocumentListIcon />
                                    <SidebarLabel>Audit log</SidebarLabel>
                                </SidebarItem>
                                <SidebarItem disabled className="pointer-events-none opacity-50">
                                    <Cog6ToothIcon />
                                    <SidebarLabel>Server settings</SidebarLabel>
                                </SidebarItem>
                            </SidebarSection>
                        )}

                        <SidebarSpacer />
                    </SidebarBody>

                    <SidebarFooter className="max-lg:hidden">
                        {auth.user ? (
                            <Dropdown>
                                <DropdownButton as={SidebarItem}>
                                    <span className="flex min-w-0 items-center gap-3">
                                        <Avatar
                                            initials={initials}
                                            square
                                            className="size-10 bg-zinc-900 text-white dark:bg-white dark:text-zinc-900"
                                        />
                                        <span className="min-w-0">
                                            <span className="block truncate text-sm/5 font-medium text-zinc-950 dark:text-white">
                                                {auth.user.name}
                                            </span>
                                            <span className="block truncate text-xs/5 font-normal text-zinc-500 dark:text-zinc-400">
                                                {formatRole(auth.user.role)}
                                            </span>
                                        </span>
                                    </span>
                                    <ChevronUpIcon />
                                </DropdownButton>
                                <DropdownMenu className="min-w-64" anchor="top start">
                                    <DropdownHeader>
                                        <div className="pr-6">
                                            <div className="text-xs text-zinc-500 dark:text-zinc-400">Signed in as</div>
                                            <div className="truncate text-sm/6 font-medium text-zinc-900 dark:text-white">
                                                {auth.user.email}
                                            </div>
                                        </div>
                                    </DropdownHeader>
                                    <DropdownDivider />
                                    <DropdownItem onClick={() => router.post('/logout')}>
                                        <ArrowRightStartOnRectangleIcon />
                                        <DropdownLabel>Log out</DropdownLabel>
                                    </DropdownItem>
                                </DropdownMenu>
                            </Dropdown>
                        ) : (
                            <SidebarItem href="/login" current={pathname === '/login'}>
                                <ArrowRightEndOnRectangleIcon />
                                <SidebarLabel>Sign in</SidebarLabel>
                            </SidebarItem>
                        )}
                    </SidebarFooter>
                </Sidebar>
            }
        >
            {auth.impersonating && auth.user && (
                <div className="mb-6 flex flex-wrap items-center justify-between gap-4 rounded-lg border border-amber-300 bg-amber-50 px-4 py-3 text-sm text-amber-950 dark:border-amber-500/30 dark:bg-amber-500/10 dark:text-amber-200">
                    <p>
                        Impersonating <strong>{auth.user.name}</strong> ({auth.user.email})
                        {auth.impersonator ? ` as ${auth.impersonator.name}` : ''}.
                    </p>
                    <Button color="amber" onClick={() => router.delete('/impersonation')}>
                        Stop Impersonating
                    </Button>
                </div>
            )}

            {typeof toast === 'string' && toast.length > 0 && (
                <div className="mb-6 rounded-lg border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-900 dark:border-emerald-500/30 dark:bg-emerald-500/10 dark:text-emerald-200">
                    {toast}
                </div>
            )}

            {title && <Heading className="mb-6">{title}</Heading>}

            {children}
        </SidebarLayout>
    );
}
