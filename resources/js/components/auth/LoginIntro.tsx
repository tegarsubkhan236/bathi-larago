import Brand from '../Brand';
import RezekiIllustration from '../RezekiIllustration';

export default function LoginIntro() {
    return (
        <section className="relative hidden min-h-screen flex-col justify-between overflow-hidden bg-work-night px-12 py-10 text-work-paper lg:flex xl:px-20 xl:py-12">
            <div aria-hidden="true" className="pointer-events-none absolute inset-0">
                <img
                    src="/gunungan-ornament.png"
                    alt=""
                    className="absolute top-[3%] left-[5%] h-[51%] max-w-[42%] object-contain opacity-20"
                />
                <img
                    src="/gunungan-ornament.png"
                    alt=""
                    className="absolute top-[50%] right-[4%] h-[51%] max-w-[42%] object-contain opacity-20"
                />
            </div>

            <div className="relative z-10">
                <Brand inverse />
            </div>

            <div className="relative z-10 flex flex-1 items-center justify-center py-8">
                <RezekiIllustration />
            </div>

            <div className="relative z-10 max-w-xl pb-8">
                <p className="font-[Georgia,serif] text-5xl leading-[1.08] tracking-[-0.055em] xl:text-6xl">
                    Seluruh bisnis.
                    <br />
                    Satu ruang kerja.
                </p>
                <div aria-hidden="true" className="mt-6 flex items-center gap-2 text-work-accent/70">
                    <span className="h-px w-16 bg-current" />
                    <span className="size-2 rotate-45 border border-current" />
                    <span className="h-px w-6 bg-current" />
                </div>
                <p className="mt-5 max-w-md text-base leading-7 text-work-light-sage">
                    Kelola unit usaha, outlet, dan akses tim dalam satu tempat yang tertata.
                </p>
            </div>

            <p className="relative z-10 text-xs text-work-sage">© Bathi · Sistem informasi bisnis</p>
        </section>
    );
}
