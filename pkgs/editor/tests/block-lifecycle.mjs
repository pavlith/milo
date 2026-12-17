import { executeSlash, filterSlash, matchSlash, moveSlash, slashCommands, slashGroups, insertCollectionAtParagraph, insertResourceAttachmentAtParagraph, insertBookmarkAtParagraph, insertMathBlockAtParagraph } from "../src/slash-commands.ts";
import assert from "node:assert/strict";
import test from "node:test";
import { getSchema } from "@tiptap/core";
import { AllSelection, EditorState, NodeSelection, TextSelection } from "@tiptap/pm/state";
import { history, undo, redo } from "@tiptap/pm/history";
import { editorKit, checkedContent } from "../src/schema.ts";
import { blockAction, blockAtPointer, moveBlocks, selectedBlocks, identifyBlocks, setBlockBackground, setAttachmentLayout, updateBookmark, turnBlocksInto } from "../src/block-actions.ts";
import { serializeBlocks, deserializeBlocks, pasteBlocks } from "../src/block-clipboard.ts";
import { MathInline, MathBlock, changeMath, insertInlineMath } from "../src/math.ts";
import { documentOutline, navigateToHeading, navigateToOutlineHeading } from "@milo-platform/editor/outline";
import { BlockIdentity } from "../src/extensions.ts";
import { assignBlockIDs, blockIDs } from "../src/blocks.ts";

const first = "a".repeat(32), second = "b".repeat(32), third = "c".repeat(32);
const schema = getSchema(editorKit());
const paragraph = (blockId, text) => schema.nodes.paragraph.create({ blockId }, schema.text(text));
const ids = state => [...blockIDs({ version: 1, content: state.doc.toJSON() })];
const stateFor = (...nodes) => EditorState.create({ schema, doc: schema.nodes.doc.create(null, nodes), plugins: [history()] });

const blockPosition = (state, id) => {
    let position;
    state.doc.descendants((node, at) => { if (node.attrs.blockId === id) position = at; });
    assert.ok(position !== undefined);
    return position;
};

test("pointer targets resolve nested atoms and text blocks without selecting the outer container", () => {
    const atom=schema.nodes.collectionEmbed.create({blockId:first,collectionId:third});
    const state=stateFor(schema.nodes.callout.create({blockId:second},[atom,paragraph(third,"text")]));
    assert.equal(blockAtPointer(state.doc,1).node,atom);
    assert.equal(blockAtPointer(state.doc,blockPosition(state,third)+2).node.attrs.blockId,third);
    assert.equal(blockAtPointer(state.doc,0).node.attrs.blockId,second);
    assert.equal(blockAtPointer(state.doc,state.doc.content.size).node.attrs.blockId,second);
});

test("dragging a sole nested block to the root preserves IDs with one undo boundary", () => {
    let state = stateFor(schema.nodes.callout.create({blockId:first}, paragraph(second,"inside")), paragraph(third,"outside"));
    const original = state.doc;
    const apply = tr => { state = state.apply(tr); };
    apply(moveBlocks(state, state.doc.content.size));
    assert.equal(state.doc.firstChild.type.name,"callout");
    assert.equal(state.doc.firstChild.firstChild.type.name,"paragraph");
    assert.equal(state.doc.firstChild.textContent,"");
    assert.equal(state.doc.lastChild.attrs.blockId,second);
    assert.equal(state.selection.$from.parent.attrs.blockId,second);
    assert.deepEqual(ids(state),[first,third,second]);
    checkedContent({version:1,content:state.doc.toJSON()});
    assert.ok(undo(state,apply));
    assert.ok(state.doc.eq(original));
    assert.ok(redo(state,apply));
    assert.equal(state.doc.lastChild.attrs.blockId,second);
});

test("save-time placeholder identity allocation does not break drag undo", () => {
    let state=stateFor(schema.nodes.callout.create({blockId:first},paragraph(second,"inside")),paragraph(third,"outside"));
    const original=state.doc;
    const apply=tr=>{state=state.apply(tr);};
    apply(moveBlocks(state,state.doc.content.size));
    apply(identifyBlocks(state,()=>"d".repeat(32)));
    assert.deepEqual(ids(state),[first,"d".repeat(32),third,second]);
    assert.ok(undo(state,apply));
    assert.ok(state.doc.eq(original));
    checkedContent({version:1,content:state.doc.toJSON()});
});

test("dragging a selected root block into a container maps its node selection", () => {
    const embed = schema.nodes.collectionEmbed.create({blockId:first,collectionId:third});
    let state = stateFor(embed, schema.nodes.callout.create({blockId:second},paragraph(third,"inside")));
    state = state.apply(state.tr.setSelection(NodeSelection.create(state.doc,0)));
    const target = embed.nodeSize + 1;
    const tr = moveBlocks(state,target);
    assert.ok(tr);
    state = state.apply(tr);
    assert.equal(state.doc.childCount,1);
    assert.equal(state.doc.firstChild.firstChild,embed);
    assert.equal(state.selection.node,embed);
    assert.deepEqual(ids(state),[second,first,third]);
    checkedContent({version:1,content:state.doc.toJSON()});
});

test("dragging a backwards sibling range between columns preserves order and selection", () => {
    const column = schema.nodes.column.create(null,[paragraph(first,"a"),paragraph(second,"b")]);
    const other = schema.nodes.column.create(null,paragraph(third,"c"));
    let state = stateFor(schema.nodes.columnLayout.create(null,[column,other]));
    const from = blockPosition(state,first)+1, to=blockPosition(state,second)+2;
    state=state.apply(state.tr.setSelection(TextSelection.create(state.doc,to,from)));
    const tr=moveBlocks(state,blockPosition(state,third));assert.ok(tr);
    state=state.apply(tr);
    assert.equal(state.doc.firstChild.firstChild.textContent,"");
    assert.equal(state.doc.firstChild.lastChild.textContent,"abc");
    assert.ok(state.selection.anchor>state.selection.head);
    assert.deepEqual(ids(state),[first,second,third]);
    checkedContent({version:1,content:state.doc.toJSON()});
});

test("dragging a required list paragraph leaves its prefix and nested list intact", () => {
    for (const [list,item] of [["bulletList","listItem"],["taskList","taskItem"]]) {
        const nested = schema.nodes[list].create(null,schema.nodes[item].create(null,paragraph(second,"child")));
        const parent = schema.nodes[item].create(null,[paragraph(first,"prefix"),nested]);
        let state=stateFor(schema.nodes[list].create(null,parent),paragraph(third,"outside"));
        const original=state.doc;
        state=state.apply(moveBlocks(state,state.doc.content.size));
        const retained=state.doc.firstChild.firstChild;
        assert.equal(retained.firstChild.type.name,"paragraph");
        assert.equal(retained.firstChild.textContent,"");
        assert.equal(retained.lastChild.textContent,"child");
        assert.equal(state.doc.lastChild.attrs.blockId,first);
        checkedContent({version:1,content:state.doc.toJSON()});
        assert.ok(undo(state,tr=>{state=state.apply(tr);}));
        assert.ok(state.doc.eq(original));
    }
});

test("cross-container drops reject self containment, inline positions and structural table moves", () => {
    let state=stateFor(schema.nodes.callout.create({blockId:first},paragraph(second,"inside")),paragraph(third,"outside"));
    state=state.apply(state.tr.setSelection(NodeSelection.create(state.doc,0)));
    assert.ok(!moveBlocks(state,1));
    assert.ok(!moveBlocks(state,state.doc.content.size-2));
    for (const target of [NaN,Infinity,-1,state.doc.content.size+1,0.5]) assert.ok(!moveBlocks(state,target));
    const cell=schema.nodes.tableCell.create(null,paragraph(first,"cell"));
    const table=schema.nodes.table.create(null,schema.nodes.tableRow.create(null,cell));
    state=stateFor(table,paragraph(second,"outside"));
    state=state.apply(state.tr.setSelection(NodeSelection.create(state.doc,2)));
    assert.ok(!moveBlocks(state,state.doc.content.size));
    state=state.apply(state.tr.setSelection(TextSelection.create(state.doc,blockPosition(state,second)+1)));
    assert.ok(!moveBlocks(state,2));
});

test("nested sibling moves preserve their container, selection direction, IDs and undo", () => {
    const container = schema.nodes.callout.create(null, [paragraph(first, "a"), paragraph(second, "b"), paragraph(third, "c")]);
    let state = stateFor(container, paragraph(null, "outside"));
    const apply = tr => { state = state.apply(tr); };
    apply(state.tr.setSelection(TextSelection.create(state.doc, 6, 2)));
    assert.equal(selectedBlocks(state).parent.type.name, "callout");
    const original = state.doc;
    apply(blockAction(state, "moveBlockDown"));
    assert.equal(state.doc.firstChild.textContent, "cab");
    assert.equal(state.doc.lastChild.textContent, "outside");
    assert.deepEqual(ids(state), [third, first, second]);
    assert.ok(state.selection.anchor > state.selection.head);
    checkedContent({ version: 1, content: state.doc.toJSON() });
    assert.equal(undo(state, apply), true);
    assert.ok(state.doc.eq(original));
    assert.equal(redo(state, apply), true);
    assert.equal(state.doc.firstChild.textContent, "cab");
});

test("nested duplicate, conversion and background affect only selected siblings", () => {
    let state = stateFor(schema.nodes.callout.create(null, [paragraph(first, "inside"), paragraph(second, "sibling")]), paragraph(third, "outside"));
    state = state.apply(blockAction(state, "duplicateBlock"));
    assert.equal(state.doc.firstChild.childCount, 3);
    assert.equal(state.doc.firstChild.child(1).attrs.blockId, null);
    state = state.apply(turnBlocksInto(state, "heading"));
    state = state.apply(setBlockBackground(state, "blue"));
    assert.equal(state.doc.firstChild.child(1).type.name, "heading");
    assert.equal(state.doc.firstChild.child(1).attrs.background, "blue");
    assert.equal(state.doc.lastChild.type.name, "paragraph");
    assert.equal(state.doc.lastChild.attrs.background, null);
    assert.deepEqual(ids(state), [first, second, third]);
    checkedContent({ version: 1, content: state.doc.toJSON() });
});

test("deleting the last nested block leaves an editable paragraph in its container", () => {
    let state = stateFor(schema.nodes.callout.create({blockId: first}, paragraph(second, "inside")), paragraph(third, "outside"));
    state = state.apply(blockAction(state, "deleteBlock"));
    assert.equal(state.doc.firstChild.type.name, "callout");
    assert.equal(state.doc.firstChild.attrs.blockId, first);
    assert.equal(state.doc.firstChild.firstChild.type.name, "paragraph");
    assert.equal(state.doc.firstChild.textContent, "");
    assert.equal(state.doc.lastChild.textContent, "outside");
    checkedContent({ version: 1, content: state.doc.toJSON() });
});

test("nested clipboard preserves its container and refuses schema-invalid replacements", () => {
    let state = stateFor(schema.nodes.callout.create(null, paragraph(first, "inside")), paragraph(second, "outside"));
    state = state.apply(state.tr.setSelection(NodeSelection.create(state.doc, 1)));
    const blocks = deserializeBlocks(serializeBlocks(state), schema);
    state = state.apply(pasteBlocks(state, blocks));
    assert.equal(state.doc.firstChild.textContent, "inside");
    assert.equal(state.doc.firstChild.firstChild.attrs.blockId, null);
    assert.equal(state.doc.lastChild.attrs.blockId, second);
    const item = schema.nodes.listItem.create(null, paragraph(first, "required"));
    state = stateFor(schema.nodes.bulletList.create(null, item));
    assert.equal(turnBlocksInto(state, "heading"), undefined);
    const heading = schema.nodes.heading.create(null, schema.text("invalid prefix"));
    state = state.apply(state.tr.setSelection(NodeSelection.create(state.doc, 2)));
    assert.equal(pasteBlocks(state, deserializeBlocks(JSON.stringify({version:1,content:{type:"doc",content:[heading.toJSON()]}}),schema)), undefined);
});

test("nested drops reject interior positions and preserve sibling boundaries", () => {
    let state = stateFor(schema.nodes.callout.create(null, [paragraph(first, "a"), paragraph(second, "b")]), paragraph(third, "outside"));
    assert.equal(moveBlocks(state, 2), undefined);
    const range = selectedBlocks(state);
    state = state.apply(moveBlocks(state, range.parentEnd));
    assert.equal(state.doc.firstChild.textContent, "ba");
    assert.equal(blockAction(state, "moveBlockDown"), undefined);
    checkedContent({version:1,content:state.doc.toJSON()});
});

test("column operations keep sibling columns and structural children intact", () => {
    const column = schema.nodes.column.create({blockId: third}, [paragraph(first, "a"), paragraph(second, "b")]);
    const other = schema.nodes.column.create(null, paragraph(null, "other"));
    let state = stateFor(schema.nodes.columnLayout.create(null, [column, other]));
    state = state.apply(blockAction(state, "moveBlockDown"));
    assert.equal(state.doc.firstChild.firstChild.textContent, "ba");
    assert.equal(state.doc.firstChild.lastChild.textContent, "other");
    assert.deepEqual(ids(state), [third, second, first]);
    state = state.apply(state.tr.setSelection(NodeSelection.create(state.doc, 1)));
    assert.equal(blockAction(state, "deleteBlock"), undefined);
    checkedContent({version:1,content:state.doc.toJSON()});
});

test("a selection across containers operates on the common ancestor's children", () => {
    let state = stateFor(schema.nodes.callout.create(null, paragraph(first, "inside")), paragraph(second, "outside"));
    state = state.apply(state.tr.setSelection(TextSelection.create(state.doc, 3, state.doc.content.size - 1)));
    assert.equal(selectedBlocks(state).parent.type.name, "doc");
    state = state.apply(blockAction(state, "deleteBlock"));
    assert.equal(state.doc.childCount, 1);
    assert.equal(state.doc.firstChild.type.name, "paragraph");
    assert.equal(state.doc.textContent, "");
});

test("block identity attributes are not copied on split or serialized to HTML", () => {
    const declarations = BlockIdentity.config.addGlobalAttributes();
    const identity = declarations[0].attributes.blockId;
    assert.equal(identity.keepOnSplit, false);
    assert.equal(identity.rendered, false);
    assert.equal(identity.parseHTML(), null);
});

test("split with fresh right identity preserves the original and supports undo/redo", () => {
    let state = stateFor(paragraph(first, "ab"));
    const apply = tr => { state = state.apply(tr); };
    // This is the ProseMirror operation with the extension's declared split
    // policy; the browser's Tiptap command dispatch is tested separately.
    apply(state.tr.split(2, 1, [{ type: schema.nodes.paragraph, attrs: { blockId: null } }]));
    assert.deepEqual(ids(state), [first]);
    assert.equal(state.doc.childCount, 2);
    assert.equal(state.doc.child(1).attrs.blockId, null);
    const saved = assignBlockIDs({ version: 1, content: state.doc.toJSON() }, () => second);
    assert.deepEqual([...blockIDs(saved)], [first, second]);
    checkedContent(saved);
    assert.equal(undo(state, apply), true);
    assert.equal(state.doc.childCount, 1);
    assert.deepEqual(ids(state), [first]);
    assert.equal(redo(state, apply), true);
    assert.equal(state.doc.childCount, 2);
    assert.deepEqual(ids(state), [first]);
});

test("joining adjacent paragraphs keeps the left identity; undo restores both", () => {
    let state = stateFor(paragraph(first, "a"), paragraph(second, "b"));
    const apply = tr => { state = state.apply(tr); };
    apply(state.tr.join(state.doc.firstChild.nodeSize));
    assert.deepEqual(ids(state), [first]);
    assert.equal(state.doc.textContent, "ab");
    assert.equal(undo(state, apply), true);
    assert.deepEqual(ids(state), [first, second]);
    assert.equal(redo(state, apply), true);
    assert.deepEqual(ids(state), [first]);
});

test("a draft copy without HTML identity receives a new ID at save", () => {
    const state = stateFor(paragraph(first, "original"), paragraph(null, "copy"));
    const copied = assignBlockIDs({ version: 1, content: state.doc.toJSON() }, () => third);
    assert.deepEqual([...blockIDs(copied)], [first, third]);
    checkedContent(copied);
    assert.throws(() => checkedContent({ version: 1, content: stateFor(paragraph(first, "original"), paragraph(first, "copy")).doc.toJSON() }));
});


test("collection slash preserves persistent text identity and removes only the query", () => {
    for (const blockId of [null, first]) {
        const node = paragraph(blockId, "/collection");
        const doc = schema.nodes.doc.create(null, [node]);
        let current = EditorState.create({schema,doc,selection:TextSelection.create(doc,node.nodeSize-1)});
        const editor = {
            isEditable:true,
            get state() { return current; },
            commands:{command(fn) {
                const tr = current.tr;
                const result = fn({tr,dispatch:()=>{}});
                if (result) current = current.apply(tr);
                return result;
            }},
        };
        assert.equal(insertCollectionAtParagraph(editor,second,null,matchSlash(current)),true);
        assert.equal(current.doc.lastChild.type.name,"collectionEmbed");
        assert.equal(current.doc.lastChild.attrs.collectionId,second);
        assert.equal(current.doc.textContent,"");
        assert.equal(current.doc.childCount,blockId ? 2 : 1);
        if (blockId) assert.equal(current.doc.firstChild.attrs.blockId,blockId);
    }
});

test("moving a backwards selection moves complete blocks and keeps selection and identities", () => {
    let state = stateFor(paragraph(first, "first"), paragraph(second, "second"), paragraph(third, "third"));
    const apply = tr => { state = state.apply(tr); };
    const start = state.doc.child(0).nodeSize;
    apply(state.tr.setSelection(TextSelection.create(state.doc, start + state.doc.child(1).nodeSize - 1, 2)));
    assert.equal(selectedBlocks(state).from, 0);
    apply(blockAction(state, "moveBlockDown"));
    assert.deepEqual(ids(state), [third, first, second]);
    assert.equal(state.selection.anchor > state.selection.head, true);
    assert.equal(state.doc.textBetween(state.selection.from, state.selection.to, " "), "irst second");
    assert.equal(undo(state, apply), true);
    assert.deepEqual(ids(state), [first, second, third]);
    assert.equal(redo(state, apply), true);
    assert.deepEqual(ids(state), [third, first, second]);
    assert.equal(blockAction(state, "moveBlockDown"), undefined);
});

test("duplicating a nested block clears copied identities and preserves inline references", () => {
    const uri = `milo://pavlith.document/document/${third}`;
    const reference = schema.nodes.resourceReference.create({ uri, label: "Page" });
    const quote = schema.nodes.blockquote.create(null, schema.nodes.paragraph.create({ blockId: first }, reference));
    let state = stateFor(quote, paragraph(second, "second"));
    state = state.apply(state.tr.setSelection(NodeSelection.create(state.doc, 0)));
    const copy = state.apply(blockAction(state, "duplicateBlock"));
    assert.deepEqual(ids(copy), [first, second]);
    assert.equal(copy.doc.child(1).firstChild.attrs.blockId, null);
    assert.equal(copy.doc.child(1).firstChild.firstChild.attrs.uri, uri);
    const stored = assignBlockIDs({ version: 1, content: copy.doc.toJSON() }, () => third);
    assert.deepEqual([...blockIDs(stored)], [first, third, second]);
    checkedContent(stored);
});

test("moving an embedded collection preserves its node selection, and deleting all leaves an editable paragraph", () => {
    const embed = schema.nodes.collectionEmbed.create({ collectionId: third, blockId: second });
    let state = stateFor(paragraph(first, "first"), embed);
    state = state.apply(state.tr.setSelection(NodeSelection.create(state.doc, state.doc.firstChild.nodeSize)));
    state = state.apply(blockAction(state, "moveBlockUp"));
    assert.equal(state.selection.node, embed);
    assert.deepEqual(ids(state), [second, first]);
    state = state.apply(state.tr.setSelection(new AllSelection(state.doc)));
    state = state.apply(blockAction(state, "deleteBlock"));
    assert.equal(state.doc.childCount, 1);
    assert.equal(state.doc.firstChild.type.name, "paragraph");
    state = state.apply(blockAction(state, "addBlock"));
    assert.equal(matchSlash(state)?.query, "");
});

test("moving directly to a drop boundary preserves identities and rejects interior positions", () => {
    const state = stateFor(paragraph(first, "first"), paragraph(second, "second"), paragraph(third, "third"));
    assert.equal(moveBlocks(state, 1), undefined);
    assert.equal(moveBlocks(state, state.doc.firstChild.nodeSize), undefined);
    assert.equal(moveBlocks(state, state.doc.child(0).nodeSize + 1), undefined);
    const moved = state.apply(moveBlocks(state, state.doc.content.size));
    assert.deepEqual(ids(moved), [second, third, first]);
    assert.equal(moved.selection.$from.parent.attrs.blockId, first);
});

test("turning text blocks into headings preserves IDs, marks, references and selection", () => {
    const reference = schema.nodes.resourceReference.create({ uri: `milo://pavlith.document/document/${third}`, label: "Page" });
    const formatted = schema.nodes.paragraph.create({blockId: first}, [schema.text("abc", [schema.marks.bold.create()]), reference]);
    let state = stateFor(formatted, paragraph(second, "second"));
    state = state.apply(state.tr.setSelection(TextSelection.create(state.doc, 2, state.doc.content.size - 1)));
    const headings = state.apply(turnBlocksInto(state, "heading"));
    assert.deepEqual(ids(headings), [first, second]);
    assert.equal(headings.doc.firstChild.type.name, "heading");
    assert.equal(headings.doc.lastChild.type.name, "heading");
    assert.equal(headings.doc.firstChild.content, formatted.content);
    assert.equal(headings.selection.from, state.selection.from);
    assert.equal(headings.selection.to, state.selection.to);
    assert.equal(turnBlocksInto(headings, "heading"), undefined);
    assert.ok(headings.apply(turnBlocksInto(headings, "paragraph")).doc.eq(state.doc));
    const embed = schema.nodes.collectionEmbed.create({ collectionId: third, blockId: second });
    assert.equal(turnBlocksInto(stateFor(embed), "heading"), undefined);
});

test("whole-block clipboard preserves references and embeds while allocating fresh identities", () => {
    const reference = schema.nodes.resourceReference.create({ uri: `milo://pavlith.document/document/${third}`, label: "Page" });
    const quote = schema.nodes.blockquote.create(null, schema.nodes.paragraph.create({ blockId: first }, reference));
    const embed = schema.nodes.collectionEmbed.create({ collectionId: third, blockId: second });
    let source = stateFor(quote, embed);
    assert.equal(serializeBlocks(source), undefined);
    source = source.apply(source.tr.setSelection(new AllSelection(source.doc)));
    const blocks = deserializeBlocks(serializeBlocks(source), schema);
    let target = stateFor(paragraph(first, "Existing"));
    target = target.apply(pasteBlocks(target, blocks));
    assert.equal(target.doc.childCount, 3);
    assert.deepEqual(ids(target), [first]);
    assert.equal(target.doc.child(1).firstChild.firstChild.attrs.uri, reference.attrs.uri);
    assert.equal(target.doc.child(2).attrs.collectionId, third);
    const allocated = [second, third];
    const saved = assignBlockIDs({ version: 1, content: target.doc.toJSON() }, () => allocated.shift());
    assert.deepEqual([...blockIDs(saved)], [first, second, third]);
});

test("whole-block paste replaces a selected block or an empty draft paragraph", () => {
    let state = stateFor(paragraph(first, "first"), paragraph(second, "second"));
    state = state.apply(state.tr.setSelection(NodeSelection.create(state.doc, 0)));
    const blocks = deserializeBlocks(serializeBlocks(state), schema);
    const pasted = state.apply(pasteBlocks(state, blocks));
    assert.equal(pasted.doc.childCount, 2);
    assert.equal(pasted.doc.firstChild.textContent, "first");
    assert.deepEqual(ids(pasted), [second]);
    const empty = stateFor(schema.nodes.paragraph.create());
    assert.equal(empty.apply(pasteBlocks(empty, blocks)).doc.childCount, 1);
    assert.throws(() => deserializeBlocks('{"version":1,"content":{"type":"doc","content":[{"type":"resourceReference","attrs":{"uri":"javascript:bad","label":"Bad"}}]}}', schema));
});

test("table width validation supports unmeasured merged columns and preserves child IDs", () => {
    const cell = schema.nodes.tableCell.create({colspan: 2, colwidth: [0, 100], align: "left"}, paragraph(first, "table"));
    const row = schema.nodes.tableRow.create(null, cell);
    const doc = stateFor(schema.nodes.table.create(null, row)).doc;
    checkedContent({version: 1, content: doc.toJSON()});
    assert.deepEqual(ids({doc}), [first]);
    for (const widths of [[-1, 100], [100, 10001], [100, 0.1]]) {
        const invalid = doc.toJSON();
        invalid.content[0].content[0].content[0].attrs = {...cell.attrs, colwidth: widths};
        assert.throws(() => checkedContent({version: 1, content: invalid}));
    }
});

test("slash commands keep a shared order for category display, search and keyboard selection", () => {
    const labels = Object.fromEntries(slashCommands.map(item => [item.id, item.id === "heading2" ? "Заголовок 2" : item.id]));
    const grouped = slashGroups.flatMap(group => slashCommands.filter(item => item.group === group).map(item => item.id));
    const all = filterSlash("", labels);
    assert.deepEqual(grouped, all);
    assert.deepEqual(filterSlash("заголовок 2", labels), ["heading2"]);
    assert.deepEqual(filterSlash("база данных", labels), ["collection"]);
    assert.equal(all[moveSlash(0, -1, all.length)], "collection");
});

test("color formatting preserves block identity and validates the stored palette", () => {
    const text = schema.text("Colored", [schema.marks.textColor.create({color: "blue"}), schema.marks.highlight.create({color: "amber"})]);
    const state = stateFor(schema.nodes.paragraph.create({blockId: first}, text));
    const colored = state.apply(setBlockBackground(state, "green"));
    assert.deepEqual(ids(colored), [first]);
    const heading = colored.apply(turnBlocksInto(colored, "heading"));
    assert.equal(heading.doc.firstChild.attrs.background, "green");
    assert.equal(heading.doc.firstChild.firstChild.marks.length, 2);
    checkedContent({version: 1, content: heading.doc.toJSON()});
    const cleared = heading.apply(setBlockBackground(heading, null));
    assert.equal(cleared.doc.firstChild.attrs.background, null);
    const invalid = heading.doc.toJSON();
    invalid.content[0].content[0].marks[0].attrs = {color: "url(https://example.test/)"};
    assert.throws(() => checkedContent({version: 1, content: invalid}));
});

test("divider insertion keeps a persisted paragraph and allocates an address for the divider", () => {
    const node = paragraph(first, "/divider");
    const doc = schema.nodes.doc.create(null, [node]);
    let state = EditorState.create({schema, doc, selection: TextSelection.create(doc, node.nodeSize - 1)});
    const editor = {
        isEditable: true,
        get state() { return state; },
        commands: { command(fn) {
            const tr = state.tr;
            const accepted = fn({tr, dispatch: () => {}});
            if (accepted) state = state.apply(tr);
            return accepted;
        } },
    };
    assert.equal(executeSlash(editor, matchSlash(state), "divider"), true);
    assert.equal(state.doc.lastChild.type.name, "horizontalRule");
    assert.deepEqual(ids(state), [first]);
    const saved = assignBlockIDs({version: 1, content: state.doc.toJSON()}, () => second);
    assert.deepEqual([...blockIDs(saved)], [first, second]);
    checkedContent(saved);
});

test("callout and nested paragraph identities survive movement and clear together on duplicate", () => {
    const callout = schema.nodes.callout.create({blockId: first}, paragraph(second, "note"));
    let state = stateFor(callout, paragraph(third, "after"));
    state = state.apply(state.tr.setSelection(NodeSelection.create(state.doc, 0)));
    const moved = state.apply(blockAction(state, "moveBlockDown"));
    assert.deepEqual(ids(moved), [third, first, second]);
    const copy = moved.apply(blockAction(moved, "duplicateBlock"));
    assert.deepEqual(ids(copy), [third, first, second]);
    assert.equal(copy.doc.lastChild.type.name, "callout");
    assert.equal(copy.doc.lastChild.textContent, "note");
    checkedContent({version: 1, content: copy.doc.toJSON()});
    assert.throws(() => checkedContent({version: 1, content: {type: "doc", content: [{type: "callout", content: [{type: "text", text: "Loose text"}]}]}}));
});

test("nested task lists persist checked state without changing task or paragraph identities", () => {
    const child = schema.nodes.taskItem.create({ checked: false, blockId: third }, paragraph(null, "Nested"));
    const item = schema.nodes.taskItem.create({ checked: false, blockId: second }, [
        paragraph(null, "Top level"), schema.nodes.taskList.create(null, child),
    ]);
    const base = stateFor(schema.nodes.taskList.create({ blockId: first }, item));
    const checked = base.apply(base.tr.setNodeMarkup(1, undefined, { ...item.attrs, checked: true }));
    assert.deepEqual(ids(checked), [first, second, third]);
    const json = checkedContent({ version: 1, content: checked.doc.toJSON() });
    const outer = json.content[0].content[0];
    assert.equal(outer.attrs.checked, true);
    assert.equal(outer.content[1].content[0].attrs.checked, false);
    outer.attrs = { ...outer.attrs, checked: "true" };
    assert.throws(() => checkedContent({ version: 1, content: json }));
});

test("slash commands can insert a nested column layout and enter its first column", () => {
    const inner = paragraph(first, "/columns");
    const layout = schema.nodes.columnLayout.create(null, [
        schema.nodes.column.create(null, inner), schema.nodes.column.createAndFill(),
    ]);
    const doc = stateFor(layout).doc;
    let state = EditorState.create({schema, doc, selection: TextSelection.create(doc, 3 + inner.content.size)});
    const editor = {
        isEditable: true,
        get state() { return state; },
        commands: { command(fn) {
            const tr = state.tr;
            const accepted = fn({tr, dispatch: () => {}});
            if (accepted) state = state.apply(tr);
            return accepted;
        } },
    };
    assert.equal(executeSlash(editor, matchSlash(state), "columns"), true);
    const host = state.doc.firstChild.firstChild;
    assert.equal(host.firstChild.attrs.blockId, first);
    assert.equal(host.lastChild.type.name, "columnLayout");
    assert.equal(host.lastChild.childCount, 2);
    assert.equal(state.selection.$from.parent.type.name, "paragraph");
    assert.equal(state.selection.$from.depth, 5);
    checkedContent({version: 1, content: state.doc.toJSON()});
});

test("toggle block has a stable address and retains the addresses of its content", () => {
    const title = schema.nodes.detailsSummary.create(null, schema.text("Summary"));
    const body = schema.nodes.detailsContent.create(null, paragraph(second, "Body"));
    const toggle = schema.nodes.details.create({blockId: first}, [title, body]);
    let state = stateFor(toggle, paragraph(third, "After"));
    state = state.apply(state.tr.setSelection(NodeSelection.create(state.doc, 0)));
    const moved = state.apply(blockAction(state, "moveBlockDown"));
    assert.deepEqual(ids(moved), [third, first, second]);
    const document = { version: 1, content: moved.doc.toJSON() };
    checkedContent(document);
    document.content.content[1].attrs = { blockId: first, open: true };
    assert.throws(() => checkedContent(document));
});

test("attachment insertion preserves an existing paragraph ID and reuses the canonical reference", () => {
    const text = "/attachment";
    const doc = stateFor(paragraph(first, text)).doc;
    let state = EditorState.create({ schema, doc, selection: TextSelection.create(doc, 1 + text.length) });
    const editor = {
        isEditable: true,
        get state() { return state; },
        commands: { command(fn) {
            const tr = state.tr;
            const result = fn({ tr, dispatch: () => {} });
            if (result) state = state.apply(tr);
            return result;
        } },
    };
    const uri = "milo://pavlith.drive/entry/" + third;
    assert.equal(insertResourceAttachmentAtParagraph(editor, "https://example.test/file", "File", matchSlash(state)), false);
    assert.equal(insertResourceAttachmentAtParagraph(editor, uri, "File", matchSlash(state)), true);
    assert.equal(state.doc.firstChild.attrs.blockId, first);
    assert.equal(state.doc.firstChild.textContent, "");
    assert.equal(state.doc.lastChild.type.name, "resourceAttachment");
    assert.equal(state.doc.lastChild.firstChild.attrs.uri, uri);
    assert.ok(state.selection instanceof NodeSelection);
    const saved = assignBlockIDs({ version: 1, content: state.doc.toJSON() }, () => second);
    assert.deepEqual([...blockIDs(saved)], [first, second]);
    checkedContent(saved);
    const selected = EditorState.create({ schema, doc: schema.nodeFromJSON(saved.content),
        selection: NodeSelection.create(schema.nodeFromJSON(saved.content), state.doc.firstChild.nodeSize) });
    const copied = deserializeBlocks(serializeBlocks(selected), schema).firstChild;
    assert.equal(copied.attrs.blockId, null);
    assert.equal(copied.firstChild.attrs.uri, uri);
    saved.content.content[1].content = [];
    assert.throws(() => checkedContent(saved));
});

test("attachment layout changes preserve identity, target, history and copy semantics", () => {
    const uri = "milo://pavlith.drive/entry/" + third;
    const atom = schema.nodes.resourceReference.create({ uri, label: "Diagram" });
    const attachment = schema.nodes.resourceAttachment.create({ blockId: first }, atom);
    let state = stateFor(attachment);
    state = state.apply(state.tr.setSelection(NodeSelection.create(state.doc, 0)));
    const change = setAttachmentLayout(state, { width: 65, align: "center", caption: "Architecture" });
    assert.ok(change);
    state = state.apply(change);
    assert.deepEqual(ids(state), [first]);
    assert.equal(state.doc.firstChild.firstChild.attrs.uri, uri);
    assert.equal(state.doc.firstChild.attrs.width, 65);
    assert.equal(state.doc.firstChild.attrs.caption, "Architecture");
    assert.equal(setAttachmentLayout(state, { width: 200 }), undefined);
    assert.equal(setAttachmentLayout(state, { blockId: second }), undefined);
    const copy = deserializeBlocks(serializeBlocks(state), schema).firstChild;
    assert.equal(copy.attrs.blockId, null);
    assert.equal(copy.attrs.width, 65);
    assert.equal(copy.attrs.caption, "Architecture");
    assert.ok(undo(state, tr => { state = state.apply(tr); }));
    assert.equal(state.doc.firstChild.attrs.width, 100);
    assert.ok(redo(state, tr => { state = state.apply(tr); }));
    assert.equal(state.doc.firstChild.attrs.width, 65);
    const json = { version: 1, content: state.doc.toJSON() };
    checkedContent(json);
    for (const attrs of [{width: 20}, {align: "bad"}, {caption: "x".repeat(513)}, {caption: null}]) {
        const bad = structuredClone(json);
        Object.assign(bad.content.content[0].attrs, attrs);
        assert.throws(() => checkedContent(bad));
    }
});

test("bookmarks keep their identity on edit and do not accept executable URLs", () => {
    const attrs = { url: "https://example.com/docs", title: "Docs", description: "Architecture" };
    const bookmark = schema.nodes.bookmark.create({ blockId: first, ...attrs });
    let state = stateFor(bookmark);
    state = state.apply(state.tr.setSelection(NodeSelection.create(state.doc, 0)));
    checkedContent({ version: 1, content: state.doc.toJSON() });
    const tr = updateBookmark(state, { ...attrs, title: "New title" });
    assert.ok(tr);
    state = state.apply(tr);
    assert.deepEqual(ids(state), [first]);
    assert.equal(state.doc.firstChild.attrs.title, "New title");
    assert.ok(undo(state, tr => { state = state.apply(tr); }));
    assert.equal(state.doc.firstChild.attrs.title, "Docs");
    const copy = deserializeBlocks(serializeBlocks(state), schema).firstChild;
    assert.equal(copy.attrs.blockId, null);
    assert.equal(copy.attrs.url, attrs.url);
    for (const url of ["javascript:alert(1)", "file:///tmp/a", "https://user@example.com", "https://example.com:0", "https://example.com/%zz", "https://example.com\n"]) {
        assert.equal(updateBookmark(state, { ...attrs, url }), undefined);
        const invalid = structuredClone(state.doc.toJSON());
        invalid.content[0].attrs.url = url;
        assert.throws(() => checkedContent({ version: 1, content: invalid }));
    }
});

test("bookmark insertion retains a saved paragraph identity", () => {
    const doc = stateFor(paragraph(first, "/bookmark")).doc;
    let state = EditorState.create({ schema, doc, selection: TextSelection.create(doc, 10) });
    const editor = { isEditable: true, get state() { return state; }, commands: { command(fn) {
        const tr = state.tr;
        const ok = fn({ tr, dispatch: () => {} });
        if (ok) state = state.apply(tr);
        return ok;
    } } };
    assert.equal(insertBookmarkAtParagraph(editor, { url: "https://example.com", title: "Example", description: "" }, matchSlash(state)), true);
    assert.equal(state.doc.firstChild.attrs.blockId, first);
    assert.equal(state.doc.lastChild.type.name, "bookmark");
    assert.ok(state.selection instanceof NodeSelection);
});

test("bookmark site name is bounded, optional and preserved on edit", () => {
    const attrs = { url: "https://example.com", title: "Title", description: "", siteName: "Example" };
    const node = schema.nodes.bookmark.create({blockId:first, ...attrs});
    let state = stateFor(node);
    state = state.apply(state.tr.setSelection(NodeSelection.create(state.doc,0)));
    checkedContent({version:1,content:state.doc.toJSON()});
    const tr = updateBookmark(state, {...attrs,siteName:"New site"});
    assert.ok(tr);
    state = state.apply(tr);
    assert.deepEqual(ids(state),[first]);
    assert.equal(state.doc.firstChild.attrs.siteName,"New site");
    assert.equal(updateBookmark(state,{...attrs,siteName:"x".repeat(129)}),undefined);
    assert.equal(updateBookmark(state,{...attrs,siteName:null}),undefined);
});

test("table of contents is an addressable atom without copied heading snapshots", () => {
    const toc = schema.nodes.tableOfContents.create({blockId: first});
    const heading = (id, level, title) => schema.nodes.heading.create({blockId:id, level}, title ? schema.text(title) : undefined);
    const nested = schema.nodes.callout.create({blockId:"d".repeat(32)}, heading(second, 2, "Nested"));
    let state = stateFor(toc, heading(third, 1, "Overview"), nested, heading(null, 3, "Draft"));
    checkedContent({version:1,content:state.doc.toJSON()});
    const items = documentOutline(state.doc);
    assert.deepEqual(items.map(item => [item.id, item.level, item.title]),
        [[third, 1, "Overview"], [second, 2, "Nested"], [null, 3, "Draft"]]);
    assert.deepEqual(documentOutline(state.doc, 1).map(item=>item.id),[third]);
    let focused = false;
    const editor = { get state(){return state;},view:{
        dispatch(tr){state=state.apply(tr);},
        focus(){focused=true;},
        nodeDOM(){return null;},
    }};
    assert.equal(navigateToHeading(editor, second),true);
    assert.equal(state.selection.$from.parent.attrs.blockId, second);
    assert.equal(focused,true);
    assert.equal(navigateToHeading(editor, "f".repeat(32)),false);
    assert.equal(navigateToOutlineHeading(editor, items[2]), true);
    assert.equal(state.selection.$from.parent.attrs.blockId, null);
    const wrongDraft = { ...items[2], title: "Not the current draft" };
    assert.equal(navigateToOutlineHeading(editor, wrongDraft), false);
    state = state.apply(state.tr.setSelection(NodeSelection.create(state.doc, 0)));
    const clipboard = serializeBlocks(state);
    assert.equal(typeof clipboard,"string");
    const copy=deserializeBlocks(clipboard,schema);
    assert.equal(copy.firstChild.attrs.blockId,null);
    assert.equal(copy.firstChild.type.name,"tableOfContents");
    const bad=structuredClone(state.doc.toJSON());
    bad.content[0].attrs.items = [third];
    assert.throws(()=>checkedContent({version:1,content:bad}));
    const noHeading = state.apply(state.tr.delete(toc.nodeSize, state.doc.content.size));
    assert.deepEqual(documentOutline(noHeading.doc),[]);
});

test("inline and block formulas persist source, reject bad structure, and undo edits", () => {
    const inline = schema.nodes.inlineMath.create({latex:"x^2"});
    const block = schema.nodes.blockMath.create({blockId:second,latex:"\\frac{a}{b}"});
    let state = stateFor(schema.nodes.paragraph.create({blockId:first},[schema.text("Equation: "),inline]),block);
    checkedContent({version:1,content:state.doc.toJSON()});
    const inlinePosition=state.doc.firstChild.nodeSize-2;
    state = state.apply(state.tr.setSelection(NodeSelection.create(state.doc,inlinePosition)));
    const change=changeMath(state,"y_1");
    assert.ok(change);
    state=state.apply(change);
    assert.deepEqual(ids(state),[first,second]);
    assert.equal(state.selection.node.attrs.latex,"y_1");
    assert.equal(undo(state,tr=>{state=state.apply(tr)}),true);
    assert.equal(state.doc.firstChild.lastChild.attrs.latex,"x^2");
    const rejected=structuredClone(state.doc.toJSON());
    rejected.content[1].attrs.latex="x\n2";
    assert.throws(()=>checkedContent({version:1,content:rejected}));
    const untrusted=structuredClone(state.doc.toJSON());
    untrusted.content[1].content=[{type:"text",text:"evil"}];
    assert.throws(()=>checkedContent({version:1,content:untrusted}));
    const copied=deserializeBlocks(serializeBlocks(state.apply(state.tr.setSelection(NodeSelection.create(state.doc,state.doc.firstChild.nodeSize)))),schema);
    assert.equal(copied.firstChild.attrs.blockId,null);
    assert.equal(copied.firstChild.attrs.latex,block.attrs.latex);
});

test("inline formula insertion preserves parent block identity", () => {
    let state = stateFor(paragraph(first,"ax"));
    state=state.apply(state.tr.setSelection(TextSelection.create(state.doc,2,3)));
    const tr=insertInlineMath(state,"\\alpha");
    assert.ok(tr);
    state=state.apply(tr);
    assert.deepEqual(ids(state),[first]);
    assert.equal(state.doc.firstChild.child(1).type.name,"inlineMath");
    assert.equal(state.doc.firstChild.child(1).attrs.latex,"\\alpha");
    assert.equal(insertInlineMath(state,""),undefined);
});

test("save-time identity allocation preserves selection and undo history", () => {
    let state = stateFor(paragraph(first,"a"), paragraph(null,"b"));
    state = state.apply(state.tr.setSelection(TextSelection.create(state.doc,2)));
    state = state.apply(state.tr.insertText("x"));
    const selection = state.selection;
    const tr = identifyBlocks(state,()=>second);
    assert.ok(tr);
    assert.equal(tr.getMeta("addToHistory"),false);
    state = state.apply(tr);
    assert.ok(state.selection.eq(selection));
    assert.deepEqual(ids(state),[first,second]);
    assert.equal(identifyBlocks(state,()=>third),undefined);
    assert.equal(undo(state,tr=>{state=state.apply(tr)}),true);
    assert.equal(state.doc.firstChild.textContent,"a");
    assert.deepEqual(ids(state),[first,second]);
    assert.equal(redo(state,tr=>{state=state.apply(tr)}),true);
    assert.equal(state.doc.firstChild.textContent,"ax");
    assert.deepEqual(ids(state),[first,second]);
});

test("save-time allocation rejects collisions before dispatch", () => {
    const state=stateFor(paragraph(first,"a"),paragraph(null,"b"));
    assert.throws(()=>identifyBlocks(state,()=>first));
    assert.equal(state.doc.lastChild.attrs.blockId,null);
});
