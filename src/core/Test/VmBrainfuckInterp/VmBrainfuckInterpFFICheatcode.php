<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $src = '+++++++++++++++++++++++++[>++++++++++++++++++++++++++++++++++++++++[>+++>+<<-]>.[->>+<<]<<-]>.';
        $srcLen = \strlen($src);

        return function ($_count) use ($src, $srcLen) {
            // Opcodes: 0='>', 1='<', 2='+', 3='-', 4='.', 5='[', 6=']'
            $ops = [];
            $jmp = [];
            $stk = [];
            $sp = 0;
            $nops = 0;
            for ($i = 0; $i < $srcLen; $i++) {
                switch ($src[$i]) {
                    case '>':
                        $ops[$nops++] = 0;
                        break;
                    case '<':
                        $ops[$nops++] = 1;
                        break;
                    case '+':
                        $ops[$nops++] = 2;
                        break;
                    case '-':
                        $ops[$nops++] = 3;
                        break;
                    case '.':
                        $ops[$nops++] = 4;
                        break;
                    case '[':
                        $stk[$sp++] = $nops;
                        $jmp[$nops] = 0;
                        $ops[$nops++] = 5;
                        break;
                    case ']':
                        $o = $stk[--$sp];
                        $jmp[$o] = $nops;
                        $jmp[$nops] = $o;
                        $ops[$nops++] = 6;
                        break;
                }
            }
            $tape = \array_fill(0, 256, 0);
            $pc = 0;
            $dp = 0;
            $acc = 0;
            while ($pc < $nops) {
                switch ($ops[$pc]) {
                    case 0:
                        $dp++;
                        $pc++;
                        break;
                    case 1:
                        $dp--;
                        $pc++;
                        break;
                    case 2:
                        $tape[$dp] = ($tape[$dp] + 1) & 255;
                        $pc++;
                        break;
                    case 3:
                        $tape[$dp] = ($tape[$dp] + 255) & 255;
                        $pc++;
                        break;
                    case 4:
                        $acc = ($acc * 31 + $tape[$dp]) % 1000003;
                        $pc++;
                        break;
                    case 5:
                        $pc = $tape[$dp] === 0 ? $jmp[$pc] + 1 : $pc + 1;
                        break;
                    case 6:
                        $pc = $tape[$dp] !== 0 ? $jmp[$pc] + 1 : $pc + 1;
                        break;
                }
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
