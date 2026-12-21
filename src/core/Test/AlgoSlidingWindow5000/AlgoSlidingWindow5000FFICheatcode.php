<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $xs = [];
        for ($i = 0; $i < $size; $i++) {
            $xs[$i] = 1 + (($i * 73 + 19) % 1000);
        }
        return function ($count) use ($xs) {
            $deq = [];
            $hd = 0;
            $tl = 0;
            $s1 = 0;
            for ($i = 0; $i < $count; $i++) {
                $v = $xs[$i];
                if ($hd < $tl && $deq[$hd] <= $i - 64) {
                    $hd++;
                }
                while ($tl > $hd && $xs[$deq[$tl - 1]] <= $v) {
                    $tl--;
                }
                $deq[$tl] = $i;
                $tl++;
                if ($i >= 63) {
                    $s1 = ($s1 + $xs[$deq[$hd]]) % 1000003;
                }
            }
            $stk = [];
            $sp = 0;
            $best = 0;
            for ($i = 0; $i <= $count; $i++) {
                $h = $i < $count ? $xs[$i] : 0;
                while ($sp > 0 && $xs[$stk[$sp - 1]] > $h) {
                    $sp--;
                    $th = $xs[$stk[$sp]];
                    $width = $sp > 0 ? ($i - $stk[$sp - 1] - 1) : $i;
                    $area = $th * $width;
                    if ($area > $best) {
                        $best = $area;
                    }
                }
                $stk[$sp] = $i;
                $sp++;
            }
            return ((($s1 + $best) % 1000003) << 32) >> 32;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
