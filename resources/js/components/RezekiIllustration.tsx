import { useEffect, useRef, useState } from 'react';

const coins = [0, 1, 2];
const poses = {
    idle: '/rezeki-cartoon-idle.png',
    pickup: '/rezeki-cartoon.png',
    lift: '/rezeki-cartoon-lift.png',
    basket: '/rezeki-cartoon-basket.png',
} as const;

type Pose = keyof typeof poses;

export default function RezekiIllustration() {
    const [collected, setCollected] = useState(0);
    const [activeCoin, setActiveCoin] = useState<number | null>(null);
    const [pose, setPose] = useState<Pose>('idle');
    const timers = useRef<ReturnType<typeof setTimeout>[]>([]);

    useEffect(() => () => timers.current.forEach(clearTimeout), []);

    function pickUpCoin() {
        if (activeCoin !== null) return;
        if (collected === coins.length) {
            setCollected(0);
            return;
        }
        if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
            setCollected(collected + 1);
            return;
        }

        setActiveCoin(collected);
        setPose('pickup');
        timers.current = [
            setTimeout(() => setPose('lift'), 320),
            setTimeout(() => setPose('basket'), 700),
            setTimeout(() => {
                setPose('idle');
                setCollected(collected + 1);
                setActiveCoin(null);
                timers.current = [];
            }, 1150),
        ];
    }

    return (
        <button
            type="button"
            onClick={pickUpCoin}
            aria-label={`Orang berpakaian Jawa mengumpulkan rezeki. ${collected} dari 3 koin terkumpul. Tekan untuk mengambil koin.`}
            className="relative block w-full max-w-[680px] cursor-pointer rounded-2xl text-left focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-work-accent"
        >
            <svg viewBox="0 0 680 410" fill="none" aria-hidden="true" className="h-auto w-full">
                <circle cx="340" cy="194" r="167" fill="#29453C" />
                <circle cx="340" cy="194" r="132" stroke="#8FAE8F" strokeOpacity=".25" />
                <path
                    d="M55 372c152-20 372-20 570 0"
                    stroke="#83A27E"
                    strokeOpacity=".5"
                    strokeWidth="2"
                    strokeLinecap="round"
                />
                {coins.map((index) => {
                    if (index < collected || index === activeCoin) return null;
                    const x = 474 + index * 22;
                    const y = 345 - (index % 2) * 9;
                    return <circle key={index} cx={x} cy={y} r="11" fill="#C8EC73" stroke="#5D793F" strokeWidth="3" />;
                })}
                {(Object.keys(poses) as Pose[]).map((frame) => (
                    <image
                        key={frame}
                        href={poses[frame]}
                        x="125"
                        y="-8"
                        width="410"
                        height="410"
                        opacity={pose === frame ? 1 : 0}
                    />
                ))}
                {coins.slice(0, collected).map((index) => (
                    <circle
                        key={index}
                        cx={234 + index * 16}
                        cy={186 - (index % 2) * 5}
                        r="8"
                        fill="#C8EC73"
                        stroke="#5D793F"
                        strokeWidth="2"
                    />
                ))}
                <path d="m486 94 4-11 4 11 11 4-11 4-4 11-4-11-11-4 11-4Z" fill="#C8EC73" fillOpacity=".8" />
            </svg>
            <span className="absolute right-4 bottom-1 rounded-full border border-white/20 bg-work-night/80 px-3 py-1.5 text-[11px] font-medium text-work-light-sage backdrop-blur-sm">
                Ketuk untuk mengumpulkan rezeki · {collected}/3
            </span>
        </button>
    );
}
