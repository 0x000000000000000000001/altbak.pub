<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $fixtureN = $size > 0 ? (int)$size : 0;
        $eu = [];
        $ev = [];
        $ew = [];
        $k = 0;
        for ($u = 0; $u < $fixtureN; $u++) {
            $eu[$k] = $u;
            $ev[$k] = ($u + 1) % $fixtureN;
            $ew[$k] = 1 + (($u * 17 + 3) % 997);
            $k++;

            $eu[$k] = $u;
            $ev[$k] = ($u * 7 + 13) % $fixtureN;
            $ew[$k] = 1 + (($u * 31 + 11) % 997);
            $k++;

            $eu[$k] = $u;
            $ev[$k] = ($u * 13 + 29) % $fixtureN;
            $ew[$k] = 1 + (($u * 47 + 5) % 997);
            $k++;
        }

        return function ($count) use ($eu, $ev, $ew, $fixtureN) {
            $n = $count < 0 ? 0 : ($count > $fixtureN ? $fixtureN : (int)$count);
            if ($n <= 1) {
                return 0;
            }
            $m = $n * 3;
            $order = [];
            for ($i = 0; $i < $m; $i++) {
                $order[$i] = ($ew[$i] << 32) | $i;
            }
            \sort($order, \SORT_NUMERIC);

            $par = [];
            $rnk = [];
            for ($i = 0; $i < $n; $i++) {
                $par[$i] = $i;
                $rnk[$i] = 0;
            }

            $total = 0;
            $taken = 0;
            $limit = $n - 1;
            for ($i = 0; $i < $m && $taken < $limit; $i++) {
                $idx = $order[$i] & 0xFFFFFFFF;
                $u = $eu[$idx];
                $v = $ev[$idx];
                if ($u >= $n || $v >= $n) {
                    continue;
                }
                $ru = $u;
                while ($par[$ru] !== $ru) {
                    $par[$ru] = $par[$par[$ru]];
                    $ru = $par[$ru];
                }
                $rv = $v;
                while ($par[$rv] !== $rv) {
                    $par[$rv] = $par[$par[$rv]];
                    $rv = $par[$rv];
                }
                if ($ru !== $rv) {
                    if ($rnk[$ru] < $rnk[$rv]) {
                        $par[$ru] = $rv;
                    } elseif ($rnk[$ru] > $rnk[$rv]) {
                        $par[$rv] = $ru;
                    } else {
                        $par[$rv] = $ru;
                        $rnk[$ru]++;
                    }
                    $total = ($total + $ew[$idx]) % 1000003;
                    $taken++;
                }
            }
            $res = ($total * 13 + $taken) % 1000003;
            return (($res << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
