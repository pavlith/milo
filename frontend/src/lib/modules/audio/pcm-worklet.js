class MiloPCM extends AudioWorkletProcessor {
    constructor() {
        super();
        this.frame = new Int16Array(2400);
        this.offset = 0;
        this.phase = 0;
        this.sum = 0;
        this.count = 0;
    }

    process(inputs) {
        const input = inputs[0]?.[0];
        if (!input) return true;
        // Average source samples over each output interval to attenuate aliases.
        for (const sample of input) {
            this.sum += sample;
            this.count++;
            this.phase += 24000;
            if (this.phase < sampleRate) continue;
            this.phase -= sampleRate;
            this.frame[this.offset++] = Math.round(Math.max(-1, Math.min(1, this.sum / this.count)) * 32767);
            this.sum = 0;
            this.count = 0;
            if (this.offset === this.frame.length) {
                this.port.postMessage(this.frame, [this.frame.buffer]);
                this.frame = new Int16Array(2400);
                this.offset = 0;
            }
        }
        return true;
    }
}

registerProcessor("milo-pcm", MiloPCM);
