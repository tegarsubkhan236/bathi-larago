import { useForm, useRemember } from '@inertiajs/react';
import { useState, type FormEvent } from 'react';
import Brand from '../Brand';

const inputClass =
    'mt-2 min-h-12 w-full rounded-lg border border-work-line bg-white px-4 text-base text-work-ink outline-none transition placeholder:text-work-muted focus-visible:border-work-forest focus-visible:ring-2 focus-visible:ring-work-forest/20 aria-invalid:border-work-error';

export default function LoginPanel({ otpSent = false }: { otpSent?: boolean }) {
    const [email, setEmail] = useRemember('', 'login-email');
    const [otpStep, setOtpStep] = useState(otpSent && email !== '');
    const [method, setMethod] = useState<'password' | 'otp'>(otpSent ? 'otp' : 'password');
    const { data, setData, post, processing, errors } = useForm({
        email,
        otp: '',
    });
    const passwordForm = useForm({ email, password: '' });

    function requestOtp(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        post('/login/otp', { onSuccess: () => setOtpStep(true) });
    }

    function verifyOtp(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        post('/login');
    }

    return (
        <section className="relative flex min-h-screen flex-col overflow-hidden px-5 py-6 sm:px-10 sm:py-9 lg:px-6 xl:px-10 2xl:px-16">
            <div aria-hidden="true" className="pointer-events-none absolute inset-0">
                <span className="absolute inset-x-0 top-0 h-px bg-work-forest/20" />
            </div>
            <div className="lg:hidden">
                <Brand />
            </div>

            <div className="relative mx-auto flex w-full max-w-md flex-1 flex-col justify-center py-12">
                <div className="mb-8">
                    <p className="text-[11px] font-bold tracking-[0.23em] text-work-forest uppercase">
                        Akses ruang kerja
                    </p>
                    <h1 className="mt-3 font-[Georgia,serif] text-4xl leading-tight tracking-[-0.045em] text-work-ink sm:text-5xl">
                        Masuk ke Bathi
                    </h1>
                    <p className="mt-3 text-sm leading-6 text-work-muted">
                        Masuk dengan password atau gunakan kode sekali pakai yang dikirim ke email.
                    </p>
                </div>

                <div className="mb-8 grid grid-cols-2 gap-2" role="group" aria-label="Metode masuk">
                    <button
                        type="button"
                        aria-pressed={method === 'password'}
                        onClick={() => setMethod('password')}
                        className={`min-h-11 rounded-lg border px-3 text-sm font-semibold ${method === 'password' ? 'border-work-forest bg-work-forest text-white' : 'border-work-line text-work-ink'}`}
                    >
                        Password
                    </button>
                    <button
                        type="button"
                        aria-pressed={method === 'otp'}
                        onClick={() => setMethod('otp')}
                        className={`min-h-11 rounded-lg border px-3 text-sm font-semibold ${method === 'otp' ? 'border-work-forest bg-work-forest text-white' : 'border-work-line text-work-ink'}`}
                    >
                        Kode OTP
                    </button>
                </div>

                {method === 'password' ? (
                    <form
                        onSubmit={(event) => {
                            event.preventDefault();
                            passwordForm.post('/login/password');
                        }}
                        className="space-y-5"
                    >
                        <div>
                            <label htmlFor="password-email" className="block text-sm font-semibold text-work-ink">
                                Email
                            </label>
                            <input
                                id="password-email"
                                name="email"
                                type="email"
                                autoComplete="username"
                                required
                                value={passwordForm.data.email}
                                onChange={(event) => {
                                    setEmail(event.target.value);
                                    passwordForm.setData('email', event.target.value);
                                    setData('email', event.target.value);
                                }}
                                aria-invalid={Boolean(passwordForm.errors.email)}
                                aria-describedby={passwordForm.errors.email ? 'password-email-error' : undefined}
                                className={inputClass}
                            />
                            {passwordForm.errors.email && (
                                <p id="password-email-error" role="alert" className="mt-2 text-sm text-work-error">
                                    {passwordForm.errors.email}
                                </p>
                            )}
                        </div>
                        <div>
                            <label htmlFor="password" className="block text-sm font-semibold text-work-ink">
                                Password
                            </label>
                            <input
                                id="password"
                                name="password"
                                type="password"
                                autoComplete="current-password"
                                required
                                value={passwordForm.data.password}
                                onChange={(event) => passwordForm.setData('password', event.target.value)}
                                aria-invalid={Boolean(passwordForm.errors.password)}
                                aria-describedby={passwordForm.errors.password ? 'password-error' : undefined}
                                className={inputClass}
                            />
                            {passwordForm.errors.password && (
                                <p id="password-error" role="alert" className="mt-2 text-sm text-work-error">
                                    {passwordForm.errors.password}
                                </p>
                            )}
                        </div>
                        <button
                            type="submit"
                            disabled={passwordForm.processing}
                            className="flex min-h-12 w-full items-center justify-between rounded-lg bg-work-accent px-4 text-sm font-semibold text-work-night transition hover:bg-work-accent-hover focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-work-forest disabled:cursor-wait disabled:opacity-60"
                        >
                            <span>{passwordForm.processing ? 'Memproses…' : 'Masuk'}</span>
                            <span aria-hidden="true">→</span>
                        </button>
                    </form>
                ) : (
                    <>
                        <ol aria-label="Tahap masuk" className="mb-8 grid grid-cols-2 gap-3">
                            <li className={`border-t-2 pt-3 ${otpStep ? 'border-work-line' : 'border-work-forest'}`}>
                                <span
                                    className={`text-xs font-semibold ${otpStep ? 'text-work-muted' : 'text-work-ink'}`}
                                >
                                    01 / Email
                                </span>
                            </li>
                            <li className={`border-t-2 pt-3 ${otpStep ? 'border-work-forest' : 'border-work-line'}`}>
                                <span
                                    className={`text-xs font-semibold ${otpStep ? 'text-work-ink' : 'text-work-muted'}`}
                                >
                                    02 / Verifikasi
                                </span>
                            </li>
                        </ol>

                        <form onSubmit={otpStep ? verifyOtp : requestOtp} className="space-y-5">
                            <div>
                                <label htmlFor="identifier" className="block text-sm font-semibold text-work-ink">
                                    Email
                                </label>
                                <input
                                    id="identifier"
                                    name="email"
                                    type="email"
                                    autoComplete="username"
                                    autoCapitalize="none"
                                    spellCheck={false}
                                    required
                                    value={data.email}
                                    readOnly={otpStep}
                                    onChange={(event) => {
                                        setEmail(event.target.value);
                                        setData('email', event.target.value);
                                    }}
                                    aria-invalid={Boolean(errors.email)}
                                    aria-describedby={errors.email ? 'identifier-error' : undefined}
                                    className={inputClass}
                                    placeholder="nama@bisnis.com"
                                />
                                {errors.email && (
                                    <p id="identifier-error" role="alert" className="mt-2 text-sm text-work-error">
                                        {errors.email}
                                    </p>
                                )}
                            </div>

                            {otpStep && (
                                <div>
                                    <label htmlFor="otp" className="block text-sm font-semibold text-work-ink">
                                        Kode verifikasi
                                    </label>
                                    <input
                                        id="otp"
                                        name="otp"
                                        type="text"
                                        inputMode="numeric"
                                        autoComplete="one-time-code"
                                        required
                                        value={data.otp}
                                        onChange={(event) => setData('otp', event.target.value)}
                                        aria-invalid={Boolean(errors.otp)}
                                        aria-describedby={errors.otp ? 'otp-help otp-error' : 'otp-help'}
                                        className={`${inputClass} tracking-[0.25em] placeholder:tracking-normal`}
                                        placeholder="6 digit kode OTP"
                                    />
                                    <p id="otp-help" className="mt-2 text-xs leading-5 text-work-muted">
                                        Kode berlaku selama 5 menit.
                                    </p>
                                    {errors.otp && (
                                        <p id="otp-error" role="alert" className="mt-2 text-sm text-work-error">
                                            {errors.otp}
                                        </p>
                                    )}
                                </div>
                            )}

                            <button
                                type="submit"
                                disabled={processing}
                                className="flex min-h-12 w-full items-center justify-between rounded-lg bg-work-accent px-4 text-sm font-semibold text-work-night transition hover:bg-work-accent-hover focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-work-forest disabled:cursor-wait disabled:opacity-60"
                            >
                                <span>
                                    {processing ? 'Memproses…' : otpStep ? 'Verifikasi dan masuk' : 'Kirim kode OTP'}
                                </span>
                                <span aria-hidden="true" className="text-lg leading-none">
                                    →
                                </span>
                            </button>
                            {otpStep && (
                                <button
                                    type="button"
                                    onClick={() => {
                                        setOtpStep(false);
                                        setData('otp', '');
                                    }}
                                    className="w-full py-1 text-sm font-semibold text-work-forest underline-offset-4 hover:underline focus-visible:outline-2 focus-visible:outline-work-forest"
                                >
                                    Ganti email
                                </button>
                            )}
                        </form>
                    </>
                )}

                <div className="mt-8 border-t border-work-line pt-5 text-xs leading-5 text-work-muted">
                    Butuh akses? Hubungi administrator bisnis Anda.
                </div>
            </div>

            <footer className="relative mx-auto flex w-full max-w-md items-center justify-between gap-3 text-xs text-work-muted">
                <span>Bathi · Ruang operasional</span>
                <span>Masuk dengan email</span>
            </footer>
        </section>
    );
}
