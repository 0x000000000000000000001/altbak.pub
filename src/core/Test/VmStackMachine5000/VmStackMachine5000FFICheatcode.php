<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        // Opcodes: 0=Push, 1=Add, 2=Sub, 3=Mul, 4=Mod, 5=Dup, 6=Swap, 7=Load, 8=Store, 9=Jnz, 10=Halt
        $ops = [
            0, 8,
            0, 8,
            0, 8,
            0, 8,
            7, 7, 1, 4, 5,
            7, 1, 4, 8,
            7, 8,
            8,
            7, 7, 6, 2, 0, 1, 4,
            7, 1, 4, 8,
            7, 0, 2, 5, 8,
            9,
            7, 10,
        ];
        $args = [
            $size, 0,
            1, 1,
            2, 2,
            0, 3,
            1, 2, 0, 1000003, 0,
            3, 0, 1000003, 3,
            2, 1,
            2,
            1, 2, 0, 0, 1000003, 0, 1000003,
            3, 0, 1000003, 3,
            0, 1, 0, 0, 0,
            8,
            3, 0,
        ];
        $progLen = \count($ops);

        return function ($_count) use ($ops, $args, $progLen) {
            $stack = \array_fill(0, 64, 0);
            $regs = [0, 0, 0, 0, 0, 0, 0, 0];
            $pc = 0;
            $sp = 0;
            while ($pc < $progLen) {
                switch ($ops[$pc]) {
                    case 10:
                        return $sp > 0 ? $stack[$sp - 1] : $regs[3];
                    case 0:
                        $stack[$sp++] = $args[$pc++];
                        break;
                    case 1:
                        $stack[$sp - 2] += $stack[$sp - 1];
                        $sp--;
                        $pc++;
                        break;
                    case 2:
                        $stack[$sp - 2] -= $stack[$sp - 1];
                        $sp--;
                        $pc++;
                        break;
                    case 3:
                        $stack[$sp - 2] *= $stack[$sp - 1];
                        $sp--;
                        $pc++;
                        break;
                    case 4:
                        $m = $args[$pc++];
                        $r = $stack[$sp - 1] % $m;
                        $stack[$sp - 1] = $r < 0 ? $r + $m : $r;
                        break;
                    case 5:
                        $stack[$sp] = $stack[$sp - 1];
                        $sp++;
                        $pc++;
                        break;
                    case 6:
                        $tmp = $stack[$sp - 2];
                        $stack[$sp - 2] = $stack[$sp - 1];
                        $stack[$sp - 1] = $tmp;
                        $pc++;
                        break;
                    case 7:
                        $stack[$sp++] = $regs[$args[$pc++]];
                        break;
                    case 8:
                        $regs[$args[$pc++]] = $stack[--$sp];
                        break;
                    case 9:
                        $v = $stack[--$sp];
                        $pc = $v !== 0 ? $args[$pc] : $pc + 1;
                        break;
                }
            }
            return $regs[3];
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
