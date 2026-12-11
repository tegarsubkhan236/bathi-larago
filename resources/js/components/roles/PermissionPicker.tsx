import { useEffect, useRef } from 'react';
import { groupPermissions, permissionInfo } from '../../lib/permissions';
import type { Permission } from '../../types/roles';

export default function PermissionPicker({
    permissions,
    selected,
    onChange,
}: {
    permissions: Permission[];
    selected: number[];
    onChange: (ids: number[]) => void;
}) {
    const chosen = new Set(selected);
    const toggle = (ids: number[], on: boolean) => {
        const next = new Set(chosen);
        ids.forEach((id) => (on ? next.add(id) : next.delete(id)));
        onChange([...next]);
    };
    return (
        <div className="space-y-4">
            <div className="flex flex-wrap items-center justify-between gap-3">
                <p className="text-sm text-work-muted">
                    {selected.length} dari {permissions.length} izin dipilih
                </p>
                <div className="flex gap-2">
                    <button
                        type="button"
                        onClick={() =>
                            toggle(
                                permissions.map((permission) => permission.id),
                                true,
                            )
                        }
                        className="rounded-lg px-2.5 py-1.5 text-xs font-semibold text-work-forest hover:bg-work-mist focus-visible:outline-2 focus-visible:outline-work-forest"
                    >
                        Pilih semua
                    </button>
                    <button
                        type="button"
                        onClick={() => onChange([])}
                        className="rounded-lg px-2.5 py-1.5 text-xs font-semibold text-work-muted hover:bg-work-mist focus-visible:outline-2 focus-visible:outline-work-forest"
                    >
                        Kosongkan
                    </button>
                </div>
            </div>
            <div className="grid gap-4 lg:grid-cols-2">
                {groupPermissions(permissions).map(({ group, permissions: items }) => {
                    const ids = items.map((permission) => permission.id);
                    const count = ids.filter((id) => chosen.has(id)).length;
                    return (
                        <fieldset key={group} className="rounded-xl border border-work-line bg-white">
                            <legend className="sr-only">{group}</legend>
                            <div className="flex items-center justify-between gap-3 border-b border-work-line-light bg-work-mist/60 px-4 py-2.5">
                                <GroupToggle
                                    label={group}
                                    checked={count === ids.length}
                                    indeterminate={count > 0 && count < ids.length}
                                    onChange={(on) => toggle(ids, on)}
                                />
                                <span className="text-xs text-work-muted">
                                    {count}/{ids.length}
                                </span>
                            </div>
                            <ul className="divide-y divide-work-line-light">
                                {items.map((permission) => (
                                    <li key={permission.id}>
                                        <label className="flex cursor-pointer items-center gap-3 px-4 py-2.5 text-sm hover:bg-work-mist/50">
                                            <input
                                                type="checkbox"
                                                checked={chosen.has(permission.id)}
                                                onChange={(event) => toggle([permission.id], event.target.checked)}
                                                className="size-4 accent-work-forest"
                                            />
                                            <span className="min-w-0 flex-1">{permissionInfo(permission).label}</span>
                                            <code className="text-[11px] text-work-muted">{permission.slug}</code>
                                        </label>
                                    </li>
                                ))}
                            </ul>
                        </fieldset>
                    );
                })}
            </div>
        </div>
    );
}

function GroupToggle({
    label,
    checked,
    indeterminate,
    onChange,
}: {
    label: string;
    checked: boolean;
    indeterminate: boolean;
    onChange: (on: boolean) => void;
}) {
    const input = useRef<HTMLInputElement>(null);
    useEffect(() => {
        if (input.current) input.current.indeterminate = indeterminate;
    }, [indeterminate]);
    return (
        <label className="flex cursor-pointer items-center gap-3 text-sm font-semibold text-work-ink">
            <input
                ref={input}
                type="checkbox"
                checked={checked}
                onChange={(event) => onChange(event.target.checked)}
                aria-label={`Pilih semua izin ${label}`}
                className="size-4 accent-work-forest"
            />
            {label}
        </label>
    );
}
