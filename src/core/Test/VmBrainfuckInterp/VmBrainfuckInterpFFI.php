<?php
// FP-style native PHP implementation; preparation is outside the timed action.

if (!\class_exists(M07FpInstr::class, false)) {
    final class M07FpInstr {
        public function __construct(
            public readonly int $tag,
            public readonly int $target = 0
        ) {}
    }
    final class M07FpState {
        public function __construct(
            public readonly int $pc,
            public readonly int $dp,
            public readonly int $acc
        ) {}
    }
    final class M07FpStep {
        public function __construct(
            public readonly bool $done,
            public readonly ?M07FpState $next,
            public readonly int $res
        ) {}
    }
}

$makeAction = function ($size) {
    return function () use ($size) {
        $peekOr = static function (int $idx, array &$arr): int {
            return ($idx >= 0 && $idx < \count($arr)) ? $arr[$idx] : 0;
        };

        $poke = static function (int $idx, int $val, array &$arr): void {
            if ($idx >= 0 && $idx < \count($arr)) {
                $arr[$idx] = $val;
            }
        };

        $tailRec = static function ($f, M07FpState $init): int {
            $st = $init;
            while (true) {
                $r = $f($st);
                if ($r->done) {
                    return $r->res;
                }
                $st = $r->next;
            }
        };

        // Tags: 0=IncPtr, 1=DecPtr, 2=IncByte, 3=DecByte, 4=Emit, 5=JmpZ, 6=JmpNZ
        $parseLoop = null;
        $parseLoop = static function (string $src, int $i, int $n, array &$ops, array &$stk) use (&$parseLoop): void {
            if ($i >= $n) {
                return;
            }
            switch ($src[$i]) {
                case '>':
                    $ops[] = new M07FpInstr(0);
                    break;
                case '<':
                    $ops[] = new M07FpInstr(1);
                    break;
                case '+':
                    $ops[] = new M07FpInstr(2);
                    break;
                case '-':
                    $ops[] = new M07FpInstr(3);
                    break;
                case '.':
                    $ops[] = new M07FpInstr(4);
                    break;
                case '[':
                    $pos = \count($ops);
                    $stk[] = $pos;
                    $ops[] = new M07FpInstr(5, 0);
                    break;
                case ']':
                    if (\count($stk) > 0) {
                        $openPos = \array_pop($stk);
                        $pos = \count($ops);
                        $ops[$openPos] = new M07FpInstr(5, $pos);
                        $ops[] = new M07FpInstr(6, $openPos);
                    }
                    break;
            }
            $parseLoop($src, $i + 1, $n, $ops, $stk);
        };

        $parseBf = static function (string $src) use ($parseLoop): array {
            $ops = [];
            $stk = [];
            $parseLoop($src, 0, \strlen($src), $ops, $stk);
            return $ops;
        };

        $execBf = static function (array $code) use ($tailRec, $peekOr, $poke): int {
            $tape = \array_fill(0, 256, 0);
            $n = \count($code);
            return $tailRec(static function (M07FpState $st) use ($code, $n, &$tape, $peekOr, $poke): M07FpStep {
                if ($st->pc < 0 || $st->pc >= $n) {
                    return new M07FpStep(true, null, $st->acc);
                }
                $instr = $code[$st->pc];
                switch ($instr->tag) {
                    case 0:
                        return new M07FpStep(false, new M07FpState($st->pc + 1, $st->dp + 1, $st->acc), 0);
                    case 1:
                        return new M07FpStep(false, new M07FpState($st->pc + 1, $st->dp - 1, $st->acc), 0);
                    case 2:
                        $v = $peekOr($st->dp, $tape);
                        $poke($st->dp, ($v + 1) % 256, $tape);
                        return new M07FpStep(false, new M07FpState($st->pc + 1, $st->dp, $st->acc), 0);
                    case 3:
                        $v = $peekOr($st->dp, $tape);
                        $poke($st->dp, ($v + 255) % 256, $tape);
                        return new M07FpStep(false, new M07FpState($st->pc + 1, $st->dp, $st->acc), 0);
                    case 4:
                        $v = $peekOr($st->dp, $tape);
                        return new M07FpStep(false, new M07FpState($st->pc + 1, $st->dp, ($st->acc * 31 + $v) % 1000003), 0);
                    case 5:
                        $v = $peekOr($st->dp, $tape);
                        return new M07FpStep(false, new M07FpState($v === 0 ? $instr->target + 1 : $st->pc + 1, $st->dp, $st->acc), 0);
                    case 6:
                        $v = $peekOr($st->dp, $tape);
                        return new M07FpStep(false, new M07FpState($v !== 0 ? $instr->target + 1 : $st->pc + 1, $st->dp, $st->acc), 0);
                    default:
                        return new M07FpStep(true, null, $st->acc);
                }
            }, new M07FpState(0, 0, 0));
        };

        $src = '+++++++++++++++++++++++++[>++++++++++++++++++++++++++++++++++++++++[>+++>+<<-]>.[->>+<<]<<-]>.';
        return function ($_count) use ($src, $parseBf, $execBf) {
            return $execBf($parseBf($src));
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
