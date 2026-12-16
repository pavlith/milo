import assert from "node:assert/strict";
import test from "node:test";
import { createSpeechSession, speechBlob, spokenText } from "../src/lib/modules/audio/speech.ts";

test("speech excludes citation links and internal markers", () => {
    assert.equal(spokenText([{text:"Answer "},{text:"[1]",target:{}},{text:" [[source:milo://owner/type/id]]"}]), "Answer");
    assert.equal(spokenText([{text:"Hello world"}]), "Hello world");
});

test("speech data is bounded and returned as MP3", async () => {
    const blob = speechBlob("YXVkaW8=");
    assert.equal(blob.type, "audio/mpeg");
    assert.equal(await blob.text(), "audio");
    assert.throws(() => speechBlob(""));
    assert.throws(() => speechBlob("not base64!"));
    assert.throws(() => speechBlob("A".repeat(6 * 1024 * 1024)));
});

test("only current speech result creates an object URL", async () => {
    const pending = [], states = [], revoked = [];
    let created = 0;
    const session = createSpeechSession((text, signal) => new Promise(resolve => pending.push({text,signal,resolve})),
        state => states.push(state), {createObjectURL: () => "blob:" + (++created), revokeObjectURL: url => revoked.push(url)});
    const first = session.start(1,"old");
    const second = session.start(2,"new");
    assert.equal(pending[0].signal.aborted, true);
    pending[0].resolve({ Data: "YQ==", ContentType: "audio/mpeg" });
    await first;
    assert.equal(created, 0);
    pending[1].resolve({ Data: "Yg==", ContentType: "audio/mpeg" });
    await second;
    assert.deepEqual(states.at(-1), {phase:"ready",index:2,url:"blob:1"});
    session.stop();
    assert.deepEqual(revoked, ["blob:1"]);
    assert.deepEqual(states.at(-1), {phase:"idle"});
});

test("failed, cancelled and oversized synthesis never creates audio", async () => {
    const states = [];
    let calls = 0, finish;
    const session = createSpeechSession((text, signal) => {
        calls++;
        if (text === "fail") return Promise.reject(Error("provider"));
        return new Promise(resolve => { finish = resolve; });
    }, state => states.push(state), {createObjectURL: () => assert.fail("unexpected URL"), revokeObjectURL: () => {}});
    await session.start(1,"x".repeat(16001));
    assert.equal(calls,0);
    await session.start(2,"fail");
    assert.deepEqual(states.at(-1), {phase:"error",index:2});
    const pending = session.start(3,"cancel");
    session.stop();
    finish({ Data: "YQ==", ContentType: "audio/mpeg" });
    await pending;
    assert.deepEqual(states.at(-1), {phase:"idle"});
});
