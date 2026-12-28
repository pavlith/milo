/// <reference path="../typings/monaco-internal.d.ts" />
import 'monaco-editor/esm/vs/base/browser/ui/codicons/codicon/codicon.css';
import 'monaco-editor/esm/vs/base/common/codicons.js';
import { getCodiconFontCharacters } from 'monaco-editor/esm/vs/base/common/codiconsUtil.js';
const characters: Record<string, number> = getCodiconFontCharacters();
export function codicon(name: string) {
    const key = name.replace(/^codicon-/, '');
    const code = characters[key];
    return code === undefined ? '' : String.fromCodePoint(code);
}
