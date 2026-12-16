const threshold = 0.013;
const maxWaitingFrames = 250;
const maxTurnFrames = 340;
const trailingSilenceFrames = 7;

export function createVoiceActivity() {
    let voicedFrames = 0;
    let silentFrames = 0;
    let waitingFrames = 0;
    let utteranceFrames = 0;
    let speaking = false;
    return function sample(level: number): "wait" | "start" | "speech" | "end" | "timeout" {
        const voiced = level >= threshold;
        if (!speaking) {
            voicedFrames = voiced ? voicedFrames + 1 : 0;
            if (++waitingFrames > maxWaitingFrames) return "timeout";
            if (voicedFrames < 2) return "wait";
            speaking = true;
            return "start";
        }
        silentFrames = voiced ? 0 : silentFrames + 1;
        if (++utteranceFrames >= maxTurnFrames || silentFrames >= trailingSilenceFrames) return "end";
        return "speech";
    };
}
