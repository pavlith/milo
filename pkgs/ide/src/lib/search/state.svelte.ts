import type { Document } from '../workspace/documents';

import type { Events, WorkbenchEvents } from '../core/events';
export interface Match {
    file: Document;
    text: string;
    line: number;
    column: number;
}
export interface SearchOptions {
    isRegex: boolean;
    isCaseSensitive: boolean;
    isWholeWords: boolean;
    preserveCase: boolean;
}
export class Search {
    query = $state('');
    replacement = $state('');
    regex = $state(false);
    whole = $state(false);
    exact = $state(false);
    preserve = $state(false);

    constructor(private events?: Events) {}
    options = $derived({
        isRegex: this.regex,
        isCaseSensitive: this.exact,
        isWholeWords: this.whole,
        preserveCase: this.preserve,
    });
    onSearch(callback: (...args: WorkbenchEvents['search']) => void) {
        return this.events?.on('search', callback);
    }
    onReplaceAll(callback: (...args: WorkbenchEvents['replaceAll']) => void) {
        return this.events?.on('replaceAll', callback);
    }
    onResultClick(callback: (match: Match) => void) {
        return this.events?.on('resultClick', callback);
    }

    showReplace = $state(true);
    validation = $state<{ type: string; text: string }>();
    private supplied = $state.raw<{ key: string; items: Match[] }>();
    private key = $derived(JSON.stringify([this.query, this.options]));
    setResult(items?: Match[]) {
        this.supplied = items ? { key: this.key, items } : undefined;
    }
    setValidateInfo(info?: string | { type: string; text: string }) {
        this.validation = typeof info === 'string' ? { type: 'info', text: info } : info;
    }
    toggleMode(status = !this.showReplace) {
        this.showReplace = status;
    }
    updateStatus(id: string, checked: boolean) {
        switch (id) {
            case 'search.matchCase':
                this.exact = checked;
                break;
            case 'search.matchWholeWord':
                this.whole = checked;
                break;
            case 'search.useRegularExpression':
                this.regex = checked;
                break;
            case 'search.preserveCase':
                this.preserve = checked;
                break;
        }
    }
    onChange(callback: (value: string, replacement: string) => void) {
        return this.events?.on('searchChange', callback);
    }

    setSearchValue(value = '') {
        this.query = value;
    }
    setReplaceValue(value = '') {
        this.replacement = value;
    }
    toggleCaseSensitive() {
        this.exact = !this.exact;
    }
    toggleWholeWord() {
        this.whole = !this.whole;
    }
    toggleRegex() {
        this.regex = !this.regex;
    }
    togglePreserveCase() {
        this.preserve = !this.preserve;
    }
    reset() {
        this.supplied = undefined;
        this.validation = undefined;
        this.showReplace = true;
        this.query = this.replacement = '';
        this.regex = this.whole = this.exact = this.preserve = false;
    }

    pattern = $derived(this.createPattern(this.query));
    createPattern(query: string) {
        if (!query) return null;
        const source = this.regex ? query : query.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
        try {
            const word = '[\\p{L}\\p{N}_]';
            return new RegExp(
                this.whole ? '(?<!' + word + ')(?:' + source + ')(?!' + word + ')' : source,
                this.exact ? 'gu' : 'giu'
            );
        } catch {
            return null;
        }
    }

    private fileMatches = new WeakMap<
        Document,
        {
            pattern: RegExp;
            value: string;
            matches: Match[];
        }
    >();

    find(files: Document[]): Match[] {
        if (this.supplied?.key === this.key) return this.supplied.items;
        const pattern = this.pattern;
        if (!pattern) return [];
        const results: Match[] = [];
        for (const file of files) {
            const value = file.value;
            let cached = this.fileMatches.get(file);
            if (cached?.pattern !== pattern || cached.value !== value) {
                const matches: Match[] = [];
                const lines = value.split('\n');
                for (let index = 0; index < lines.length; index += 1) {
                    const text = lines[index];
                    pattern.lastIndex = 0;
                    for (const match of text.matchAll(pattern)) {
                        matches.push({ file, text, line: index + 1, column: match.index + 1 });
                    }
                }
                pattern.lastIndex = 0;
                cached = { pattern, value, matches };
                this.fileMatches.set(file, cached);
            }
            for (const match of cached.matches) results.push(match);
        }
        return results;
    }

    replace(files: Document[]) {
        const pattern = this.pattern;
        if (!pattern) return;
        for (const file of files) {
            const value = file.value
                .split('\n')
                .map((line) =>
                    this.regex && !this.preserve
                        ? line.replace(pattern, this.replacement)
                        : line.replace(pattern, (match: string) => {
                            const text = this.replacement;
                            if (!this.preserve || !match) return text;
                            if (match.toUpperCase() === match) return text.toUpperCase();
                            if (match.toLowerCase() === match) return text.toLowerCase();
                            if (match[0] === match[0].toUpperCase())
                                return text.charAt(0).toUpperCase() + text.slice(1);
                            return text;
                        })
                )
                .join('\n');
            if (file.value !== value) file.value = value;
        }
    }
}
