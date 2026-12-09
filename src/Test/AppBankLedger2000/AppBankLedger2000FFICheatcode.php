<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $names = [];
        for ($i = 0; $i < 64; $i++) {
            $names[$i] = 'acct_' . $i;
        }
        $tKind = [];
        $tSrc = [];
        $tDst = [];
        $tAmt = [];
        for ($i = 0; $i < $size; $i++) {
            if ($i < 64) {
                $tKind[$i] = 0;
                $tSrc[$i] = $names[$i];
                $tDst[$i] = '';
                $tAmt[$i] = 500 + (($i * 37) % 500);
            } else {
                $m = $i % 5;
                if ($m === 0) {
                    $tKind[$i] = 0;
                    $tSrc[$i] = $names[($i * 7) & 63];
                    $tDst[$i] = '';
                    $tAmt[$i] = 50 + (($i * 13) % 200);
                } elseif ($m === 1) {
                    $tKind[$i] = 1;
                    $tSrc[$i] = $names[($i * 11) & 63];
                    $tDst[$i] = '';
                    $tAmt[$i] = 30 + (($i * 17) % 300);
                } else {
                    $tKind[$i] = 2;
                    $tSrc[$i] = $names[($i * 13 + 3) & 63];
                    $tDst[$i] = $names[($i * 29 + 7) & 63];
                    $tAmt[$i] = 20 + (($i * 19) % 180);
                }
            }
        }

        return function ($count) use ($tKind, $tSrc, $tDst, $tAmt) {
            $bals = [];
            $rej = 0;
            $fees = 0;
            for ($i = 0; $i < $count; $i++) {
                $k = $tKind[$i];
                if ($k === 0) {
                    $src = $tSrc[$i];
                    $bals[$src] = ($bals[$src] ?? 0) + $tAmt[$i];
                } elseif ($k === 1) {
                    $src = $tSrc[$i];
                    $amt = $tAmt[$i];
                    $cur = $bals[$src] ?? 0;
                    if ($cur < $amt) {
                        $rej++;
                    } else {
                        $bals[$src] = $cur - $amt;
                    }
                } else {
                    $amt = $tAmt[$i];
                    $fee = \intdiv($amt, 50);
                    if ($fee < 1) {
                        $fee = 1;
                    }
                    $src = $tSrc[$i];
                    $dst = $tDst[$i];
                    $curS = $bals[$src] ?? 0;
                    if ($src === $dst || $curS < $amt + $fee) {
                        $rej++;
                    } else {
                        $bals[$src] = $curS - $amt - $fee;
                        $bals[$dst] = ($bals[$dst] ?? 0) + $amt;
                        $fees = ($fees + $fee) % 1000003;
                    }
                }
            }
            \ksort($bals, \SORT_STRING);
            $bsum = 0;
            foreach ($bals as $b) {
                $bsum = ($bsum * 3 + $b) % 1000003;
            }
            return ($bsum + $fees * 7 + $rej * 19) % 1000003;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
