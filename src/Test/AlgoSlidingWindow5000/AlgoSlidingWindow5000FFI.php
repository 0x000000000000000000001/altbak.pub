<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $mod = function ($a, $b) {
            $r = $a % $b;
            return $r < 0 ? $r + $b : $r;
        };
        $runST = function ($f) {
            return $f();
        };
        $peekOr = function ($idx, &$arr) {
            return ($idx >= 0 && $idx < \count($arr)) ? $arr[$idx] : 0;
        };
        $poke = function ($idx, $val, &$arr) {
            if ($idx >= 0 && $idx < \count($arr)) {
                $arr[$idx] = $val;
            }
        };

        $popBack = null;
        $popBack = function (&$xs, $hd, $tl, $v, &$deq) use (&$popBack, $peekOr) {
            if ($tl <= $hd) {
                return $tl;
            }
            $idx = $peekOr($tl - 1, $deq);
            if ($peekOr($idx, $xs) <= $v) {
                return $popBack($xs, $hd, $tl - 1, $v, $deq);
            }
            return $tl;
        };

        $swStep = function ($k, $n, &$xs, &$deq, $st) use ($peekOr, $poke, $popBack, $mod) {
            if ($st->i >= $n) {
                return (object)['done' => true, 'val' => $st->acc];
            }
            $v = $peekOr($st->i, $xs);
            $hd1 = $st->hd;
            if ($st->hd < $st->tl) {
                $front = $peekOr($st->hd, $deq);
                if ($front <= $st->i - $k) {
                    $hd1 = $st->hd + 1;
                }
            }
            $tl1 = $popBack($xs, $hd1, $st->tl, $v, $deq);
            $poke($tl1, $st->i, $deq);
            $tl2 = $tl1 + 1;
            $acc = $st->acc;
            if ($st->i >= $k - 1) {
                $bestIdx = $peekOr($hd1, $deq);
                $acc = $mod($acc + $peekOr($bestIdx, $xs), 1000003);
            }
            return (object)[
                'done' => false,
                'st' => (object)['i' => $st->i + 1, 'hd' => $hd1, 'tl' => $tl2, 'acc' => $acc],
            ];
        };

        $slidingWindowMax = function ($k, $xs) use ($runST, $swStep) {
            return $runST(function () use ($k, $xs, $swStep) {
                $n = \count($xs);
                $deq = \array_fill(0, $n, 0);
                $st = (object)['i' => 0, 'hd' => 0, 'tl' => 0, 'acc' => 0];
                for (;;) {
                    $step = $swStep($k, $n, $xs, $deq, $st);
                    if ($step->done) {
                        return $step->val;
                    }
                    $st = $step->st;
                }
            });
        };

        $popLoop = null;
        $popLoop = function (&$heights, $i, $h, $sp, $best, &$stk) use (&$popLoop, $peekOr) {
            if ($sp <= 0) {
                return (object)['sp' => $sp, 'best' => $best];
            }
            $topIdx = $peekOr($sp - 1, $stk);
            $topH = $peekOr($topIdx, $heights);
            if ($topH > $h) {
                $sp1 = $sp - 1;
                if ($sp1 === 0) {
                    $width = $i;
                } else {
                    $prevIdx = $peekOr($sp1 - 1, $stk);
                    $width = $i - $prevIdx - 1;
                }
                $area = $topH * $width;
                if ($area > $best) {
                    $best = $area;
                }
                return $popLoop($heights, $i, $h, $sp1, $best, $stk);
            }
            return (object)['sp' => $sp, 'best' => $best];
        };

        $lrStep = function ($n, &$heights, &$stk, $st) use ($peekOr, $poke, $popLoop) {
            if ($st->i > $n) {
                return (object)['done' => true, 'val' => $st->best];
            }
            $h = $st->i < $n ? $peekOr($st->i, $heights) : 0;
            $res = $popLoop($heights, $st->i, $h, $st->sp, $st->best, $stk);
            $poke($res->sp, $st->i, $stk);
            return (object)[
                'done' => false,
                'st' => (object)['i' => $st->i + 1, 'sp' => $res->sp + 1, 'best' => $res->best],
            ];
        };

        $largestRect = function ($heights) use ($runST, $lrStep) {
            return $runST(function () use ($heights, $lrStep) {
                $n = \count($heights);
                $stk = \array_fill(0, $n + 1, 0);
                $st = (object)['i' => 0, 'sp' => 0, 'best' => 0];
                for (;;) {
                    $step = $lrStep($n, $heights, $stk, $st);
                    if ($step->done) {
                        return $step->val;
                    }
                    $st = $step->st;
                }
            });
        };

        $xs = [];
        for ($i = 0; $i < $size; $i++) {
            $xs[] = 1 + $mod($i * 73 + 19, 1000);
        }

        return function ($count) use ($xs, $slidingWindowMax, $largestRect, $mod) {
            $arr = $count === \count($xs) ? $xs : \array_slice($xs, 0, $count);
            $s1 = $slidingWindowMax(64, $arr);
            $s2 = $largestRect($arr);
            return (($mod($s1 + $s2, 1000003) << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
