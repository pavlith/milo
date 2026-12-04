// The host allows these calls only between active Mail and Contacts sessions.
export type ContactRecipient = { id: string; name: string; email: string };

export type ContactMailRequest =
    | { operation: "available" }
    | { operation: "search"; search: string }
    | { operation: "find" | "open" | "compose"; email: string }
    | { operation: "add"; name: string; email: string };

export function contactMail(call: (request: ContactMailRequest) => Promise<unknown>) {
    return {
        available: () => call({ operation: "available" }) as Promise<boolean>,
        search: (search: string) => call({ operation: "search", search }) as Promise<ContactRecipient[]>,
        find: (email: string) => call({ operation: "find", email }) as Promise<ContactRecipient[]>,
        open: (email: string) => call({ operation: "open", email }) as Promise<boolean>,
        add: (name: string, email: string) => call({ operation: "add", name, email }) as Promise<boolean>,
        compose: (email: string) => call({ operation: "compose", email }) as Promise<boolean>,
    };
}

export type ContactMail = ReturnType<typeof contactMail>;
