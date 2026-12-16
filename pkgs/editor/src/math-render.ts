/** Restricted TeX vocabulary: render only text/MathML via createElementNS.
 * Unknown commands or malformed expressions stay visible as inert LaTeX. */
export type MathTerm = { tag: "mrow" | "mn" | "mi" | "mo" | "mfrac" | "msqrt" | "msup" | "msub" | "msubsup"; text?: string; children?: MathTerm[] };

export function validMathLatex(value: unknown): value is string {
    return typeof value === "string" && value.length > 0 && value.length <= 512 &&
        value.trim().length > 0 && !/[\p{Cc}\p{Cs}]/u.test(value);
}

const commands: Record<string, [MathTerm["tag"], string]> = {
    alpha:["mi","α"], beta:["mi","β"], gamma:["mi","γ"], delta:["mi","δ"], theta:["mi","θ"],
    lambda:["mi","λ"], mu:["mi","μ"], pi:["mi","π"], sigma:["mi","σ"], phi:["mi","φ"],
    omega:["mi","ω"], Gamma:["mi","Γ"], Delta:["mi","Δ"], Theta:["mi","Θ"],
    Sigma:["mo","∑"], Pi:["mo","∏"], sum:["mo","∑"], prod:["mo","∏"],
    int:["mo","∫"], infty:["mi","∞"], times:["mo","×"], cdot:["mo","⋅"],
    pm:["mo","±"], leq:["mo","≤"], geq:["mo","≥"], neq:["mo","≠"],
    to:["mo","→"], rightarrow:["mo","→"], leftarrow:["mo","←"],
    sin:["mi","sin"], cos:["mi","cos"], tan:["mi","tan"], log:["mi","log"], ln:["mi","ln"],
};

/** A tiny bounded parser, not a general TeX interpreter. */
export function parseMathLatex(source: string): MathTerm[] | null {
    if (!validMathLatex(source)) return null;
    let offset = 0, tokens = 0;
    const mrow = (children: MathTerm[]): MathTerm => ({ tag:"mrow", children });
    function group(depth: number): MathTerm {
        if (source[offset] !== "{") throw Error("group expected");
        offset++;
        const children = row(depth + 1, true);
        if (!children.length) throw Error("empty group");
        return mrow(children);
    }
    function atom(depth: number): MathTerm {
        if (depth > 12 || ++tokens > 384) throw Error("math budget");
        const char = source[offset++];
        if (char === "{") {
            const children = row(depth + 1, true);
            if (!children.length) throw Error("empty group");
            return mrow(children);
        }
        if (char === "\\") {
            const match = /^[a-zA-Z]+/.exec(source.slice(offset));
            if (!match) throw Error("unknown command");
            offset += match[0].length;
            if (match[0] === "frac") return { tag:"mfrac", children:[group(depth),group(depth)] };
            if (match[0] === "sqrt") return { tag:"msqrt", children:[group(depth)] };
            const symbol = Object.hasOwn(commands, match[0]) ? commands[match[0]] : undefined;
            if (!symbol) throw Error("unsupported command");
            return { tag:symbol[0], text:symbol[1] };
        }
        if (/[0-9]/.test(char)) {
            let number = char;
            while (offset < source.length && /[0-9.]/.test(source[offset])) number += source[offset++];
            return { tag:"mn", text:number };
        }
        if (/\p{L}/u.test(char)) return { tag:"mi", text:char };
        if ("+-*/=(),|[]:;!%.".includes(char)) return { tag:"mo", text:char };
        throw Error("unsupported math symbol");
    }
    function row(depth: number, close: boolean): MathTerm[] {
        if (depth > 12) throw Error("math depth");
        const result: MathTerm[] = [];
        while (offset < source.length) {
            const char = source[offset];
            if (char === "}") {
                if (!close) throw Error("unexpected brace");
                offset++;
                return result;
            }
            if (char === " ") { offset++; continue; }
            if (char === "^" || char === "_") {
                offset++;
                const base = result.pop();
                if (!base || offset >= source.length) throw Error("missing script");
                const argument = source[offset] === "{" ? group(depth) : atom(depth);
                if (char === "^" && base.tag === "msub" && base.children) {
                    result.push({tag:"msubsup",children:[base.children[0],base.children[1],argument]});
                } else if (char === "_" && base.tag === "msup" && base.children) {
                    result.push({tag:"msubsup",children:[base.children[0],argument,base.children[1]]});
                } else {
                    if (base.tag === "msubsup") throw Error("duplicate script");
                    result.push({tag:char === "^" ? "msup" : "msub",children:[base,argument]});
                }
                continue;
            }
            result.push(atom(depth));
            if (result.length > 256) throw Error("math width");
        }
        if (close) throw Error("unclosed group");
        return result;
    }
    try {
        const items = row(0, false);
        return items.length ? items : null;
    } catch { return null; }
}

const NS = "http://www.w3.org/1998/Math/MathML";
export function renderMath(target: HTMLElement, latex: string, display: boolean): boolean {
    const terms = parseMathLatex(latex);
    if (!terms) {
        const fallback = document.createElement("code");
        fallback.textContent = latex;
        target.replaceChildren(fallback);
        return false;
    }
    function create(term: MathTerm): Element {
        const result = document.createElementNS(NS, term.tag);
        if (term.text !== undefined) result.textContent = term.text;
        for (const child of term.children ?? []) result.append(create(child));
        return result;
    }
    const root = document.createElementNS(NS, "math");
    root.setAttribute("display", display ? "block" : "inline");
    root.setAttribute("aria-label", latex);
    for (const term of terms) root.append(create(term));
    target.replaceChildren(root);
    return true;
}
