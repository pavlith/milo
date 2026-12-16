import assert from "node:assert/strict";
import test from "node:test";
import { createVoiceActivity } from "../src/lib/modules/audio/voice-activity.ts";

test("voice activity rejects a single peak and commits after trailing silence", () => {
    const sample = createVoiceActivity();
    assert.equal(sample(.02), "wait");
    assert.equal(sample(0), "wait");
    assert.equal(sample(.02), "wait");
    assert.equal(sample(.02), "start");
    for (let i = 0; i < 6; i++) assert.equal(sample(0), "speech");
    assert.equal(sample(.02), "speech");
    for (let i = 0; i < 6; i++) assert.equal(sample(0), "speech");
    assert.equal(sample(0), "end");
});

test("voice activity bounds silent listening and continuous speech", () => {
    const silent = createVoiceActivity();
    for (let i = 0; i < 250; i++) assert.equal(silent(0), "wait");
    assert.equal(silent(0), "timeout");

    const speech = createVoiceActivity();
    speech(.1);
    assert.equal(speech(.1), "start");
    for (let i = 0; i < 339; i++) assert.equal(speech(.1), "speech");
    assert.equal(speech(.1), "end");
});
