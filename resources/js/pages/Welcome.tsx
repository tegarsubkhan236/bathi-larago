import { Head } from '@inertiajs/react';
import LoginIntro from '../components/auth/LoginIntro';
import LoginPanel from '../components/auth/LoginPanel';

export default function Welcome({ otpSent = false }: { otpSent?: boolean }) {
    return (
        <main className="min-h-screen bg-work-canvas text-work-ink lg:grid lg:grid-cols-[minmax(0,3fr)_minmax(360px,2fr)]">
            <Head title="Masuk" />
            <LoginIntro />
            <LoginPanel otpSent={otpSent} />
        </main>
    );
}
