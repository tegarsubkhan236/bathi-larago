type Choice = { value: string; label: string };

export function ChoiceButtons({
    label,
    choices,
    value,
    onChange,
    large = false,
}: {
    label: string;
    choices: Choice[];
    value: string;
    onChange: (value: string) => void;
    large?: boolean;
}) {
    return (
        <div role="radiogroup" aria-label={label} className="flex flex-wrap gap-2">
            {choices.map((choice) => (
                <button
                    key={choice.value}
                    type="button"
                    role="radio"
                    aria-checked={choice.value === value}
                    onClick={() => onChange(choice.value)}
                    className={`rounded-lg border px-4 font-semibold transition-colors ${
                        large ? 'min-h-14 min-w-36 text-base' : 'min-h-11 text-sm'
                    } ${
                        choice.value === value
                            ? 'border-work-forest bg-work-accent text-work-ink'
                            : 'border-work-line bg-white text-work-ink hover:bg-work-mist'
                    }`}
                >
                    {choice.label}
                </button>
            ))}
        </div>
    );
}
