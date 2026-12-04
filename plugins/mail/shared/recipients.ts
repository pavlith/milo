export function replaceRecipient(value: string, email: string) {
    return recipientText(value.slice(0, value.lastIndexOf(",") + 1), [email]);
}

export function recipientText(value: string, emails: string[]) {
    const current = value.trim().replace(/,\s*$/u, "");
    const seen = new Set(current.split(",").map((email) => email.trim().toLowerCase()));
    const next = [current].filter(Boolean);
    for (const email of emails) {
        if (seen.has(email.toLowerCase())) continue;
        seen.add(email.toLowerCase());
        next.push(email);
    }
    return next.join(", ");
}
