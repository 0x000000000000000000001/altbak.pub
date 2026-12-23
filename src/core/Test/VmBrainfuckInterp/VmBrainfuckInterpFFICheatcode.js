// Imperative native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const src = '+++++++++++++++++++++++++[>++++++++++++++++++++++++++++++++++++++++[>+++>+<<-]>.[->>+<<]<<-]>.';
  const srcLen = src.length;

  return (_count) => {
    // Opcodes: 0='>', 1='<', 2='+', 3='-', 4='.', 5='[', 6=']'
    const ops = new Int32Array(srcLen);
    const jmp = new Int32Array(srcLen);
    const stk = new Int32Array(srcLen);
    let sp = 0;
    let nops = 0;
    for (let i = 0; i < srcLen; i++) {
      switch (src.charCodeAt(i)) {
        case 62: // '>'
          ops[nops++] = 0;
          break;
        case 60: // '<'
          ops[nops++] = 1;
          break;
        case 43: // '+'
          ops[nops++] = 2;
          break;
        case 45: // '-'
          ops[nops++] = 3;
          break;
        case 46: // '.'
          ops[nops++] = 4;
          break;
        case 91: // '['
          stk[sp++] = nops;
          jmp[nops] = 0;
          ops[nops++] = 5;
          break;
        case 93: { // ']'
          const o = stk[--sp];
          jmp[o] = nops;
          jmp[nops] = o;
          ops[nops++] = 6;
          break;
        }
      }
    }
    const tape = new Uint8Array(256);
    let pc = 0;
    let dp = 0;
    let acc = 0;
    while (pc < nops) {
      switch (ops[pc]) {
        case 0:
          dp++;
          pc++;
          break;
        case 1:
          dp--;
          pc++;
          break;
        case 2:
          tape[dp] = (tape[dp] + 1) & 255;
          pc++;
          break;
        case 3:
          tape[dp] = (tape[dp] + 255) & 255;
          pc++;
          break;
        case 4:
          acc = (acc * 31 + tape[dp]) % 1000003;
          pc++;
          break;
        case 5:
          pc = tape[dp] === 0 ? jmp[pc] + 1 : pc + 1;
          break;
        case 6:
          pc = tape[dp] !== 0 ? jmp[pc] + 1 : pc + 1;
          break;
      }
    }
    return acc;
  };
};
