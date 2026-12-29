import { Head, Link, usePage } from '@inertiajs/react';
import coverArt from '../../images/cover-art.svg';
import type { SharedProps } from '@/types';

type WelcomeProps = {
    laravelVersion: string;
};

type Feature = {
    title: string;
    kicker: string;
    page: number;
    blurb: string;
    action: { href: string; label: string } | { note: string };
};

const paperGrain = `url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='240' height='240'%3E%3Cfilter id='n'%3E%3CfeTurbulence type='fractalNoise' baseFrequency='.85' numOctaves='3' stitchTiles='stitch'/%3E%3CfeColorMatrix values='0 0 0 0 .1 0 0 0 0 .08 0 0 0 0 .05 0 0 0 .12 0'/%3E%3C/filter%3E%3Crect width='100%25' height='100%25' filter='url(%23n)'/%3E%3C/svg%3E")`;
const halftone = 'radial-gradient(rgb(27 24 19 / 0.13) 1px, transparent 1.4px)';
const wornInk = `url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='160' height='160'%3E%3Cfilter id='w'%3E%3CfeTurbulence type='fractalNoise' baseFrequency='.9' numOctaves='2' seed='7'/%3E%3CfeColorMatrix values='0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 -2.6 2.35'/%3E%3C/filter%3E%3Crect width='100%25' height='100%25' filter='url(%23w)'/%3E%3C/svg%3E")`;
const misregistered = { textShadow: '3px 3px 0 #1b1813' };
const burst =
    'polygon(50% 0%,61% 12%,75% 4%,78% 20%,94% 18%,88% 34%,100% 42%,88% 54%,98% 68%,82% 72%,84% 88%,68% 84%,61% 100%,50% 88%,39% 100%,32% 84%,16% 88%,18% 72%,2% 68%,12% 54%,0% 42%,12% 34%,6% 18%,22% 20%,25% 4%,39% 12%)';

export default function Welcome({ laravelVersion }: WelcomeProps) {
    const { auth } = usePage<SharedProps>().props;
    const signIn = { href: '/login', label: 'Sign in' };

    const features: Feature[] = [
        {
            title: 'Administration',
            kicker: 'The Keepers of the Station',
            page: 12,
            blurb: 'Manage the hosting service, user accounts, and invitations.',
            action: auth.can.manageApp
                ? { href: '/admin/users', label: 'Open' }
                : auth.user
                  ? { note: 'Admin access required' }
                  : signIn,
        },
        {
            title: 'Gamemaster',
            kicker: 'Architect of Worlds',
            page: 27,
            blurb: 'Create and run a game, invite players, and oversee campaigns.',
            action: auth.can.createGames
                ? { href: '/games', label: 'Open' }
                : auth.user
                  ? { note: 'Game Master access required' }
                  : signIn,
        },
        {
            title: 'Player',
            kicker: 'Master of a Starfaring Species',
            page: 41,
            blurb: 'Explore your species, colonies, fleets, and known space.',
            action: auth.user ? { href: '/dashboard', label: 'Open' } : signIn,
        },
    ];

    return (
        <div
            className="min-h-screen bg-[#f4efe3] px-3 py-6 font-['Old_Standard_TT',Georgia,serif] text-[#1b1813] sm:px-6 sm:py-10"
            style={{ backgroundImage: paperGrain }}
        >
            <Head title="A galaxy awaits · Sidereal Dominion" />

            <main className="mx-auto max-w-5xl border-4 border-[#1b1813] p-1">
                <div className="border border-[#1b1813] px-4 pb-8 sm:px-8">
                    <div className="flex items-center justify-between border-b-2 border-[#1b1813] py-2 font-['Oswald',sans-serif] text-[11px] font-medium tracking-[0.2em] uppercase sm:text-xs">
                        <span>Vol. I · No. 1</span>
                        <span className="hidden sm:inline">Thrilling Tales of Interstellar Conquest</span>
                        <span className="flex items-center gap-2">
                            <img src="/favicon.svg" alt="" className="size-5" />
                            25¢
                        </span>
                    </div>

                    <header className="relative py-4 text-center sm:py-6">
                        <h1 className="font-['Alfa_Slab_One',serif] leading-[0.85] uppercase">
                            <span
                                className="block text-[clamp(3rem,13vw,8.5rem)] tracking-tight text-[#b04a3a]"
                                style={misregistered}
                            >
                                Sidereal
                            </span>
                            <span className="mt-1 block text-[clamp(1.75rem,7.5vw,4.75rem)] tracking-[0.12em]">
                                Dominion
                            </span>
                        </h1>
                        <p className="mx-auto mt-3 w-fit border-y-2 border-[#1b1813] px-4 py-1 font-['Special_Elite',monospace] text-sm sm:text-base">
                            A Game of Star-Spanning Empire · Play by E-Mail
                        </p>
                    </header>

                    <section className="grid items-start gap-6 md:grid-cols-[1fr_17rem]">
                        <figure className="relative border-2 border-[#1b1813] p-2">
                            <div
                                className="border border-[#1b1813] bg-[length:5px_5px]"
                                style={{ backgroundImage: halftone }}
                            >
                                <img
                                    src={coverArt}
                                    alt="A finned rocket blasts past a ringed planet while a helmeted explorer points to the stars"
                                    className="w-full mix-blend-multiply"
                                />
                            </div>
                            <div
                                className="absolute -top-5 -right-3 flex size-28 rotate-12 items-center justify-center bg-[#b04a3a] text-center font-['Oswald',sans-serif] text-sm/4 font-bold text-[#f4efe3] uppercase sm:-right-5 sm:size-32 sm:text-base/5"
                                style={{ clipPath: burst }}
                            >
                                New!
                                <br />
                                Turn
                                <br />
                                Based!
                            </div>
                            <figcaption className="mt-2 text-center font-['Special_Elite',monospace] text-xs">
                                “Beyond that star lies our destiny!” — see page 41
                            </figcaption>
                        </figure>

                        <aside className="flex flex-col gap-5">
                            <ul className="font-['Oswald',sans-serif] text-3xl/none font-bold uppercase sm:text-[2.6rem]/none md:text-[2.15rem]/none">
                                {['Explore!', 'Expand!', 'Exploit!', 'Exterminate!'].map((word, i) => (
                                    <li
                                        key={word}
                                        className={`border-b-2 border-[#1b1813] py-2 ${i % 2 ? 'text-[#b04a3a]' : ''}`}
                                    >
                                        {word}
                                    </li>
                                ))}
                            </ul>

                            <p className="text-lg/6 italic">
                                A multiplayer saga of exploration, economics, diplomacy, and conflict among the stars!
                                Join an invited game, command your species, and discover what lies beyond your home
                                system!
                            </p>

                            <div className="border-2 border-dashed border-[#1b1813] p-4 text-center">
                                <p className="font-['Alfa_Slab_One',serif] text-xl uppercase">Send no money!</p>
                                <p className="mt-1 font-['Special_Elite',monospace] text-xs">
                                    {auth.user
                                        ? `Welcome back, ${auth.user.name}. Your empire awaits.`
                                        : 'Commissions by invitation only. Report for duty below.'}
                                </p>
                                <div className="mt-3 flex flex-col gap-2">
                                    {auth.user ? (
                                        <>
                                            <CouponButton href="/dashboard">Go to Dashboard</CouponButton>
                                            <CouponButton href="/games" outline>
                                                Browse Games
                                            </CouponButton>
                                        </>
                                    ) : (
                                        <CouponButton href="/login">Sign in</CouponButton>
                                    )}
                                </div>
                            </div>
                        </aside>
                    </section>

                    <section aria-labelledby="contents" className="mt-10">
                        <h2
                            id="contents"
                            className="border-y-4 border-double border-[#1b1813] py-1 text-center font-['Oswald',sans-serif] text-lg font-bold tracking-[0.3em] uppercase"
                        >
                            In This Issue
                        </h2>
                        <ol className="mt-4 grid gap-6 sm:grid-cols-3">
                            {features.map((feature) => (
                                <li key={feature.title} className="flex flex-col">
                                    <div className="flex items-baseline gap-2 font-['Oswald',sans-serif] text-xl font-bold uppercase">
                                        <span>{feature.title}</span>
                                        <span className="flex-1 border-b-2 border-dotted border-[#1b1813]" />
                                        <span className="text-[#b04a3a]">{feature.page}</span>
                                    </div>
                                    <p className="text-sm italic">{feature.kicker}</p>
                                    <p className="mt-2 flex-1 text-base/6">{feature.blurb}</p>
                                    <p className="mt-3 font-['Special_Elite',monospace] text-sm">
                                        {'href' in feature.action ? (
                                            <Link
                                                href={feature.action.href}
                                                className="underline decoration-2 underline-offset-4 hover:text-[#b04a3a]"
                                            >
                                                {feature.action.label} →
                                            </Link>
                                        ) : (
                                            <span
                                                className="inline-flex -rotate-6 flex-col items-center rounded-sm border-[3px] border-[#b04a3a] px-3 py-1 text-[#b04a3a] uppercase opacity-85 mix-blend-multiply"
                                                style={{ maskImage: wornInk, WebkitMaskImage: wornInk }}
                                            >
                                                <span className="font-['Alfa_Slab_One',serif] text-lg/5 tracking-[0.15em]">
                                                    Restricted
                                                </span>
                                                <span className="border-t-2 border-[#b04a3a] text-[10px] tracking-wider">
                                                    {feature.action.note}
                                                </span>
                                            </span>
                                        )}
                                    </p>
                                </li>
                            ))}
                        </ol>
                    </section>

                    <footer className="mt-10 border-t-2 border-[#1b1813] pt-3 text-center font-['Special_Elite',monospace] text-[11px] leading-5">
                        Sidereal Dominion is published whenever the turn processes. All characters are fictitious; any
                        resemblance to actual species, living or extinct, is purely coincidental. Printed on genuine
                        Laravel for Go v{laravelVersion} presses.
                    </footer>
                </div>
            </main>
        </div>
    );
}

function CouponButton({ href, outline, children }: { href: string; outline?: boolean; children: string }) {
    return (
        <Link
            href={href}
            className={`border-2 border-[#1b1813] px-4 py-2 font-['Oswald',sans-serif] text-sm font-bold tracking-widest uppercase shadow-[3px_3px_0_#1b1813] transition hover:translate-x-px hover:translate-y-px hover:shadow-[2px_2px_0_#1b1813] ${
                outline ? 'bg-transparent' : 'bg-[#b04a3a] text-[#f4efe3]'
            }`}
        >
            {children}
        </Link>
    );
}
