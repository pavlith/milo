interface Normalized {
    text: string;
    starts: number[];
    ends: number[];
}

const cache = new Map<string, Normalized>();
const mark = /\p{M}/gu;
const separator = /[^\p{L}\p{N}]/u;

function normalize(value: string) {
    const cached = cache.get(value);
    if (cached) return cached;
    const result: Normalized = { text: "", starts: [], ends: [] };
    let offset = 0;
    for (const char of value) {
        const folded = char.toLowerCase().normalize("NFD").replace(mark, "");
        result.text += folded;
        for (let index = 0; index < folded.length; index++) {
            result.starts.push(offset);
            result.ends.push(offset + char.length);
        }
        offset += char.length;
        if (!folded && result.ends.length) result.ends[result.ends.length - 1] = offset;
    }
    // Titles and other metadata recur across keystrokes. Bound the cache for dynamic provider results.
    if (cache.size >= 1024) cache.delete(cache.keys().next().value!);
    cache.set(value, result);
    return result;
}

export function searchTerms(query: string) {
    return normalize(query).text.trim().split(/\s+/).filter(Boolean);
}

function wordMatch(text: string, word: string) {
    const first = text.indexOf(word);
    if (first === 0) return { score: 500, start: 0 };
    if (first !== -1) {
        for (let at = first; at !== -1; at = text.indexOf(word, at + 1)) {
            if (separator.test(text[at - 1])) return { score: 440 - Math.min(at, 39), start: at };
        }
        return { score: 380 - Math.min(first, 39), start: first };
    }
    const positions: number[] = [];
    let at = -1;
    for (let index = 0; index < word.length; index++) {
        at = text.indexOf(word[index], at + 1);
        if (at === -1) return;
        positions.push(at);
    }
    const gaps = at - positions[0] + 1 - word.length;
    return { score: 180 - Math.min(gaps, 89), positions };
}

export function fuzzyScore(terms: readonly string[], fields: readonly (string | undefined)[]) {
    if (!terms.length) return 0;
    const normalized = fields.map((field) => field ? normalize(field).text : "");
    const exact = terms.join(" ");
    if (normalized[0]?.trim().replace(/\s+/g, " ") === exact) return 1000;
    let score = 0;
    for (const term of terms) {
        let best = 0;
        for (const [index, field] of normalized.entries()) {
            const match = wordMatch(field, term);
            if (match) best = Math.max(best, match.score - (index === 0 ? 0 : 80));
        }
        if (!best) return;
        score += best;
    }
    return score / terms.length;
}

export function rankMatches<T extends { id: string }>(
    items: readonly T[],
    terms: readonly string[],
    fields: (item: T) => readonly (string | undefined)[],
    priority: (item: T) => number = () => 0
) {
    return items
        .flatMap((item) => {
            const score = fuzzyScore(terms, fields(item));
            return score === undefined ? [] : [{ item, score: score + priority(item) }];
        })
        .sort((a, b) => b.score - a.score || (a.item.id < b.item.id ? -1 : Number(a.item.id > b.item.id)))
        .map(({ item }) => item);
}

export function highlightMatch(value: string, terms: readonly string[]) {
    if (!terms.length) return [{ text: value, match: false }];
    const { text, starts, ends } = normalize(value);
    const marked = new Set<number>();
    for (const term of terms) {
        const match = wordMatch(text, term);
        if (!match) continue;
        const positions = match.positions ?? Array.from({ length: term.length }, (_, index) => match.start! + index);
        for (const position of positions) {
            for (let offset = starts[position]; offset < ends[position]; offset++) marked.add(offset);
        }
    }
    const parts: { text: string; match: boolean }[] = [];
    let start = 0;
    for (let offset = 1; offset <= value.length; offset++) {
        if (offset === value.length || marked.has(offset) !== marked.has(start)) {
            parts.push({ text: value.slice(start, offset), match: marked.has(start) });
            start = offset;
        }
    }
    return parts;
}
