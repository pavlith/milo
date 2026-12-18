/** Monaco's public chord encoding, without loading its editor runtime. */
export const KeyChord = (firstPart: number, secondPart: number) => firstPart | ((secondPart & 0xffff) << 16) >>> 0;
