import assert from "node:assert/strict";
import test from "node:test";
import { appendTranscript, encodeRecording, maxRecordingBytes, recordMicrophone } from "../src/lib/modules/audio/recording.ts";

function capture() {
    const track = Object.assign(new EventTarget(), { stopped: false, stop() { this.stopped = true; } });
    const recorder = Object.assign(new EventTarget(), {
        state: "inactive", mimeType: "audio/webm",
        start() { this.state = "recording"; },
        stop() {
            this.state = "inactive";
            this.dispatchEvent(Object.assign(new Event("dataavailable"), { data: new Blob(["audio"]) }));
            this.dispatchEvent(new Event("stop"));
        },
    });
    return { track, recorder, driver: {
        open: async () => ({ getTracks: () => [track] }),
        recorder: () => recorder,
    }};
}

test("explicit finish returns a local blob and releases the microphone", async () => {
    const { track, driver } = capture();
    const cancel = new AbortController(), finish = new AbortController();
    const blob = await recordMicrophone(cancel.signal, finish.signal, () => finish.abort(), driver);
    assert.equal(await blob.text(), "audio");
    assert.equal(blob.type, "audio/webm");
    assert.equal(track.stopped, true);
    assert.equal(await encodeRecording(blob, cancel.signal), "YXVkaW8=");
});

test("cancel discards recording and releases microphone", async () => {
    const { track, driver } = capture();
    const cancel = new AbortController(), finish = new AbortController();
    await assert.rejects(recordMicrophone(cancel.signal, finish.signal, () => cancel.abort(), driver));
    assert.equal(track.stopped, true);
});

test("permission granted after cancellation releases the late stream", async () => {
    const { track, driver } = capture();
    const cancel = new AbortController(), finish = new AbortController();
    let grant;
    const pending = recordMicrophone(cancel.signal, finish.signal, () => assert.fail("recorded after cancel"),
        { ...driver, open: () => new Promise(resolve => { grant = resolve; }) });
    cancel.abort();
    grant({ getTracks: () => [track] });
    await assert.rejects(pending);
    assert.equal(track.stopped, true);
});

test("unexpected stop and oversized chunks discard audio", async () => {
    for (const oversize of [false, true]) {
        const { track, recorder, driver } = capture();
        const cancel = new AbortController(), finish = new AbortController();
        await assert.rejects(recordMicrophone(cancel.signal, finish.signal, () => {
            if (oversize) recorder.dispatchEvent(Object.assign(new Event("dataavailable"), { data: new Blob([new Uint8Array(maxRecordingBytes + 1)]) }));
            else recorder.stop();
        }, driver));
        assert.equal(track.stopped, true);
    }
});

test("transcription appends to the draft without silently truncating", () => {
    assert.equal(appendTranscript("Existing text", " more "), "Existing text more");
    assert.equal(appendTranscript("Existing\n", "more"), "Existing\nmore");
    assert.throws(() => appendTranscript("draft", " "));
    assert.throws(() => appendTranscript("x".repeat(4000), "more"));
});
