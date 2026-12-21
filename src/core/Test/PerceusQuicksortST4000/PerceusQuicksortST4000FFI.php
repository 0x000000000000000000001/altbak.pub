<?php
// FP-style native PHP implementation; preparation is outside the timed action.

if (!\class_exists(M05FpStep::class, false)) {
    final class M05FpStep {
        public function __construct(
            public readonly bool $done,
            public readonly mixed $next,
            public readonly int $res
        ) {}
    }
    final class M05FpPartState {
        public function __construct(
            public readonly int $i,
            public readonly int $j
        ) {}
    }
    final class M05FpFillState {
        public function __construct(
            public readonly int $i,
            public readonly int $seed
        ) {}
    }
}

$makeAction = function ($size) {
    return function () use ($size) {
        $tailRec = static function ($f, $init): int {
            $s = $init;
            while (true) {
                $st = $f($s);
                if ($st->done) {
                    return $st->res;
                }
                $s = $st->next;
            }
        };

        $peekOr = static function (int $idx, array &$arr): int {
            return ($idx >= 0 && $idx < \count($arr)) ? $arr[$idx] : 0;
        };

        $poke = static function (int $idx, int $val, array &$arr): void {
            if ($idx >= 0 && $idx < \count($arr)) {
                $arr[$idx] = $val;
            }
        };

        $swapAt = static function (int $i, int $j, array &$arr) use ($peekOr, $poke): void {
            $vi = $peekOr($i, $arr);
            $vj = $peekOr($j, $arr);
            $poke($i, $vj, $arr);
            $poke($j, $vi, $arr);
        };

        $partition = static function (array &$arr, int $lo, int $hi) use ($tailRec, $peekOr, $swapAt): int {
            $mid = ($lo + $hi) >> 1;
            $swapAt($mid, $hi, $arr);
            $pivot = $peekOr($hi, $arr);
            return $tailRec(static function (M05FpPartState $st) use (&$arr, $hi, $pivot, $peekOr, $swapAt): M05FpStep {
                if ($st->j >= $hi) {
                    $swapAt($st->i, $hi, $arr);
                    return new M05FpStep(true, null, $st->i);
                }
                $vj = $peekOr($st->j, $arr);
                if ($vj <= $pivot) {
                    $swapAt($st->i, $st->j, $arr);
                    return new M05FpStep(false, new M05FpPartState($st->i + 1, $st->j + 1), 0);
                }
                return new M05FpStep(false, new M05FpPartState($st->i, $st->j + 1), 0);
            }, new M05FpPartState($lo, $lo));
        };

        $qsort = null;
        $qsort = static function (array &$arr, int $lo, int $hi) use (&$qsort, $partition): void {
            if ($lo >= $hi) {
                return;
            }
            $p = $partition($arr, $lo, $hi);
            $qsort($arr, $lo, $p - 1);
            $qsort($arr, $p + 1, $hi);
        };

        $checksum = static function (array &$xs, int $n) use ($tailRec, $peekOr): int {
            return $tailRec(static function (M05FpFillState $st) use (&$xs, $n, $peekOr): M05FpStep {
                if ($st->i >= $n) {
                    return new M05FpStep(true, null, $st->seed);
                }
                $v = $peekOr($st->i, $xs);
                return new M05FpStep(
                    false,
                    new M05FpFillState($st->i + 1, ($st->seed * 31 + $v + $st->i) % 1000003),
                    0
                );
            }, new M05FpFillState(0, 0));
        };

        $input = [];
        $tailRec(static function (M05FpFillState $st) use (&$input, $size): M05FpStep {
            if ($st->i >= $size) {
                return new M05FpStep(true, null, 0);
            }
            $next = ($st->seed * 11035 + 12345) % 65521;
            $input[] = $next;
            return new M05FpStep(false, new M05FpFillState($st->i + 1, $next), 0);
        }, new M05FpFillState(0, 12345));

        return function ($count) use ($input, $size, $qsort, $checksum) {
            $arr = $count === $size ? $input : \array_slice($input, 0, $count);
            if ($count > 1) {
                $qsort($arr, 0, $count - 1);
            }
            return $checksum($arr, $count);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
