import { Controller } from './base';
import type { Match } from '../search/state.svelte';
export class SearchController extends Controller {
    setSearchValue = (value = '') => this.bench.search.setSearchValue(value);
    setReplaceValue = (value = '') => this.bench.search.setReplaceValue(value);
    toggleMode = (status?: boolean) => this.bench.search.toggleMode(status);
    setValidateInfo = (info?: string | { type: string; text: string }) =>
        this.bench.search.setValidateInfo(info);
    getSearchIndex = (text: string, query = this.bench.search.query) => {
        const pattern = this.bench.search.createPattern(query);
        return pattern ? text.search(pattern) : -1;
    };
    onChange = (query: string, replacement: string) => {
        this.setSearchValue(query);
        this.setReplaceValue(replacement);
    };
    onSearch = (value = this.bench.search.query, replacement = this.bench.search.replacement) => {
        this.onChange(value, replacement);
        return this.bench.matches;
    };
    onResultClick = (match: Match) => {
        this.bench.events.emit('resultClick', match);
        this.bench.jump(match.file, match.line, match.column);
    };
    replaceAll = async () => {
        const b = this.bench;
        const search = b.search;
        if (
            !b.matches.length ||
            b.changing ||
            !(await b.dialogs.confirm(b.prefs.t('search.replaceAll') + '?'))
        )
            return;
        b.events.emit('replaceAll', search.query, search.replacement);
        const files = [...new Set(b.matches.map((match) => match.file))];
        search.replace(files);
        for (const file of files)
            if (b.dirty(file) && !b.groups.some((group) => group.tabs.includes(file))) b.open(file);
    };
}
