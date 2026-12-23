<?php
// FP-style native PHP implementation; preparation is outside the timed action.

if (!\class_exists(M06FpOp::class, false)) {
    final class M06FpOp {
        public function __construct(
            public readonly int $tag,
            public readonly int $arg = 0
        ) {}
    }
    final class M06FpState {
        public function __construct(
            public readonly int $pc,
            public readonly int $sp
        ) {}
    }
    final class M06FpStep {
        public function __construct(
            public readonly bool $done,
            public readonly ?M06FpState $next,
            public readonly int $res
        ) {}
    }
}

$makeAction = function ($size) {
    return function () use ($size) {
        $mod = static function (int $a, int $b): int {
            $r = $a % $b;
            return $r < 0 ? $r + $b : $r;
        };

        $peekOr = static function (int $idx, array &$arr): int {
            return ($idx >= 0 && $idx < \count($arr)) ? $arr[$idx] : 0;
        };

        $poke = static function (int $idx, int $val, array &$arr): void {
            if ($idx >= 0 && $idx < \count($arr)) {
                $arr[$idx] = $val;
            }
        };

        $tailRec = static function ($f, M06FpState $init): int {
            $st = $init;
            while (true) {
                $r = $f($st);
                if ($r->done) {
                    return $r->res;
                }
                $st = $r->next;
            }
        };

        // Tags: 0=Push, 1=Add, 2=Sub, 3=Mul, 4=Mod, 5=Dup, 6=Swap, 7=Load, 8=Store, 9=Jnz, 10=Halt
        $prog = [
            new M06FpOp(0, $size), new M06FpOp(8, 0),
            new M06FpOp(0, 1), new M06FpOp(8, 1),
            new M06FpOp(0, 2), new M06FpOp(8, 2),
            new M06FpOp(0, 0), new M06FpOp(8, 3),
            new M06FpOp(7, 1), new M06FpOp(7, 2), new M06FpOp(1), new M06FpOp(4, 1000003), new M06FpOp(5),
            new M06FpOp(7, 3), new M06FpOp(1), new M06FpOp(4, 1000003), new M06FpOp(8, 3),
            new M06FpOp(7, 2), new M06FpOp(8, 1),
            new M06FpOp(8, 2),
            new M06FpOp(7, 1), new M06FpOp(7, 2), new M06FpOp(6), new M06FpOp(2), new M06FpOp(0, 1000003), new M06FpOp(1), new M06FpOp(4, 1000003),
            new M06FpOp(7, 3), new M06FpOp(1), new M06FpOp(4, 1000003), new M06FpOp(8, 3),
            new M06FpOp(7, 0), new M06FpOp(0, 1), new M06FpOp(2), new M06FpOp(5), new M06FpOp(8, 0),
            new M06FpOp(9, 8),
            new M06FpOp(7, 3), new M06FpOp(10),
        ];
        $progLen = \count($prog);

        return function ($_count) use ($prog, $progLen, $tailRec, $peekOr, $poke, $mod) {
            $stack = \array_fill(0, 64, 0);
            $regs = \array_fill(0, 8, 0);
            return $tailRec(static function (M06FpState $st) use ($prog, $progLen, &$stack, &$regs, $peekOr, $poke, $mod): M06FpStep {
                if ($st->pc < 0 || $st->pc >= $progLen) {
                    return new M06FpStep(true, null, $peekOr(3, $regs));
                }
                $op = $prog[$st->pc];
                switch ($op->tag) {
                    case 10:
                        return new M06FpStep(true, null, $st->sp > 0 ? $peekOr($st->sp - 1, $stack) : $peekOr(3, $regs));
                    case 0:
                        $poke($st->sp, $op->arg, $stack);
                        return new M06FpStep(false, new M06FpState($st->pc + 1, $st->sp + 1), 0);
                    case 1:
                        $b = $peekOr($st->sp - 1, $stack);
                        $a = $peekOr($st->sp - 2, $stack);
                        $poke($st->sp - 2, $a + $b, $stack);
                        return new M06FpStep(false, new M06FpState($st->pc + 1, $st->sp - 1), 0);
                    case 2:
                        $b = $peekOr($st->sp - 1, $stack);
                        $a = $peekOr($st->sp - 2, $stack);
                        $poke($st->sp - 2, $a - $b, $stack);
                        return new M06FpStep(false, new M06FpState($st->pc + 1, $st->sp - 1), 0);
                    case 3:
                        $b = $peekOr($st->sp - 1, $stack);
                        $a = $peekOr($st->sp - 2, $stack);
                        $poke($st->sp - 2, $a * $b, $stack);
                        return new M06FpStep(false, new M06FpState($st->pc + 1, $st->sp - 1), 0);
                    case 4:
                        $a = $peekOr($st->sp - 1, $stack);
                        $poke($st->sp - 1, $mod($a, $op->arg), $stack);
                        return new M06FpStep(false, new M06FpState($st->pc + 1, $st->sp), 0);
                    case 5:
                        $a = $peekOr($st->sp - 1, $stack);
                        $poke($st->sp, $a, $stack);
                        return new M06FpStep(false, new M06FpState($st->pc + 1, $st->sp + 1), 0);
                    case 6:
                        $b = $peekOr($st->sp - 1, $stack);
                        $a = $peekOr($st->sp - 2, $stack);
                        $poke($st->sp - 2, $b, $stack);
                        $poke($st->sp - 1, $a, $stack);
                        return new M06FpStep(false, new M06FpState($st->pc + 1, $st->sp), 0);
                    case 7:
                        $v = $peekOr($op->arg, $regs);
                        $poke($st->sp, $v, $stack);
                        return new M06FpStep(false, new M06FpState($st->pc + 1, $st->sp + 1), 0);
                    case 8:
                        $v = $peekOr($st->sp - 1, $stack);
                        $poke($op->arg, $v, $regs);
                        return new M06FpStep(false, new M06FpState($st->pc + 1, $st->sp - 1), 0);
                    case 9:
                        $v = $peekOr($st->sp - 1, $stack);
                        return new M06FpStep(false, new M06FpState($v !== 0 ? $op->arg : $st->pc + 1, $st->sp - 1), 0);
                    default:
                        return new M06FpStep(true, null, $peekOr(3, $regs));
                }
            }, new M06FpState(0, 0));
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
