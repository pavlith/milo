import { Node } from "@tiptap/core";
import { NodeSelection, type EditorState, type Transaction } from "@tiptap/pm/state";
import { closeHistory } from "@tiptap/pm/history";
import { renderMath, validMathLatex } from "./math-render.ts";
export { validMathLatex, parseMathLatex } from "./math-render.ts";

export const MathInline = Node.create({
    name:"inlineMath", group:"inline", inline:true, atom:true, selectable:true, marks:"",
    addAttributes(){return {latex:{default:"",rendered:false}};},
    parseHTML(){return [];},
    renderHTML({node}){return ["span",{"data-milo-math":""},node.attrs.latex];},
    renderText({node}){return node.attrs.latex;},
});

export const MathBlock = Node.create({
    name:"blockMath", group:"block", atom:true, selectable:true, marks:"",
    addAttributes(){return {latex:{default:"",rendered:false}};},
    parseHTML(){return [];},
    renderHTML({node}){return ["div",{"data-milo-math-block":""},node.attrs.latex];},
    renderText({node}){return node.attrs.latex;},
});

function viewForMath(node: any, display: boolean) {
    const dom = document.createElement(display ? "div" : "span");
    dom.className = display ? "milo-math-block" : "milo-math-inline";
    dom.contentEditable = "false";
    let latex = "";
    function update(value: string) {
        if (latex === value) return;
        latex = value;
        renderMath(dom, value, display);
    }
    update(node.attrs.latex);
    return {
        dom,
        update(next: typeof node) {
            if (next.type !== node.type) return false;
            update(next.attrs.latex);
            return true;
        },
        selectNode(){dom.classList.add("ProseMirror-selectednode");},
        deselectNode(){dom.classList.remove("ProseMirror-selectednode");},
        ignoreMutation(){return true;},
    };
}

export const HostedMathInline = MathInline.extend({
    addNodeView(){return ({node}) => viewForMath(node,false);},
});
export const HostedMathBlock = MathBlock.extend({
    addNodeView(){return ({node}) => viewForMath(node,true);},
});

export function changeMath(state: EditorState, latex: string): Transaction | undefined {
    if (!validMathLatex(latex) || !(state.selection instanceof NodeSelection)) return;
    const selected = state.selection.node;
    if (selected.type.name !== "inlineMath" && selected.type.name !== "blockMath" ||
        selected.attrs.latex === latex) return;
    const tr = closeHistory(state.tr).setNodeMarkup(state.selection.from, undefined, {...selected.attrs,latex});
    tr.setSelection(NodeSelection.create(tr.doc,state.selection.from));
    return tr;
}

export function insertInlineMath(state: EditorState, latex: string): Transaction | undefined {
    if (!validMathLatex(latex)) return;
    const { $from, $to } = state.selection;
    if (!$from.sameParent($to) || !$from.parent.inlineContent ||
        !["paragraph","heading"].includes($from.parent.type.name)) return;
    const node = state.schema.nodes.inlineMath.create({latex});
    return closeHistory(state.tr).replaceSelectionWith(node, false).scrollIntoView();
}
