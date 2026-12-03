import type { TranslationKey } from '@/lib/i18n';
import type { RoleSummary } from '@/types/inertia';

type Translate = (key: TranslationKey) => string;

/** Seeded roles have translations; a role added later falls back to its stored English name. */
export function roleLabel(role: RoleSummary, t: Translate) {
    const key = `roles.${role.key}` as TranslationKey;
    const name = t(key);
    const scope = t(`scopes.${role.scope_type}` as TranslationKey);

    return { name: name === key ? role.name : name, scope: role.scope_id ? `${scope} ${role.scope_id}` : scope };
}
