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
    onResultClick = (match: Match) => this.bench.selectSearchMatch(match);
    replaceAll = () => this.bench.replaceAllMatches();
}
