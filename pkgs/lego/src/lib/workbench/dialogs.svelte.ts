interface Request {
    title: string;
    initial?: string;
    resolve: (value: string | null) => void;
}
export class Dialogs {
    current = $state.raw<Request>();
    private queue: Request[] = [];
    private ask(title: string, initial?: string) {
        return new Promise<string | null>((resolve) => {
            const request = { title, initial, resolve };
            if (this.current) this.queue.push(request);
            else this.current = request;
        });
    }
    prompt(title: string, initial = '') {
        return this.ask(title, initial);
    }
    async confirm(title: string) {
        return (await this.ask(title)) !== null;
    }
    finish(value: string | null) {
        const previous = this.current;
        this.current = this.queue.shift();
        previous?.resolve(value);
    }
    dispose() {
        while (this.current) this.finish(null);
    }
}
