<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () {
        $tblTag = [0, 1, 3, 4, 5, 2, 5, 0];
        $tblA = [17, 3, 11, 23, 13, 50, 0, 31];
        $tblB = [3, 19, 0, 29, 0, 400000, 0, 2];
        $tblP = [false, false, false, false, true, false, false, false];

        return function ($n) use ($tblTag, $tblA, $tblB, $tblP) {
            $total = 42;
            $energy = 7;
            $count = 0;
            $acc = 0;

            for ($i = 0; $i < $n; $i++) {
                $m = $i % 6;
                if ($m === 0) {
                    $a1 = (($i * 7 + $total) % 97) + 1;
                    $b1 = ($i % 5) + 1;
                    $total = ($total + $a1 * $b1) % 1000003;
                    $count++;
                    $s1 = ($a1 + $b1 * 3) % 997;
                } elseif ($m === 1) {
                    $a1 = ($i % 7) + 2;
                    $b1 = ($i * 3 + 11) % 89;
                    $total = ($total * $a1 + $b1) % 1000003;
                    $energy = ($energy + $b1) % 1009;
                    $s1 = ($a1 * 13 + $b1) % 997;
                } elseif ($m === 2) {
                    if ($total < 100) {
                        $total = 100;
                    } elseif ($total > 500000) {
                        $total = 500000;
                    }
                    $count++;
                    $s1 = (500000 - 100 + 7) % 997;
                } elseif ($m === 3) {
                    $a1 = ($i * 11 + 3) % 43;
                    $total = ($total + $a1 * 7 + $energy) % 1000003;
                    $energy = ($energy + $a1) % 1009;
                    $s1 = ($a1 * 19 + 5) % 997;
                } elseif ($m === 4) {
                    $a1 = ($i * 5 + 2) % 61;
                    $b1 = ($total + $i) % 59;
                    $total = ($total + $a1 * 3 + $b1 * 5) % 1000003;
                    $energy = ($energy + $a1 + $b1) % 1009;
                    $count++;
                    $s1 = ($a1 * 7 + $b1 * 11) % 997;
                } else {
                    if (($i % 12) === 5) {
                        $count++;
                        $s1 = 13;
                    } else {
                        $a1 = ($i * 3 + 7) % 37;
                        $total = ($total + $a1 * 11) % 1000003;
                        $energy = ($energy + $a1) % 1009;
                        $s1 = ($a1 * 23 + 1) % 997;
                    }
                }

                $idx = $i & 7;
                $t2 = $tblTag[$idx];
                $a2 = $tblA[$idx];
                $b2 = $tblB[$idx];
                if ($t2 === 0) {
                    $total = ($total + $a2 * $b2) % 1000003;
                    $count++;
                    $s2 = ($a2 + $b2 * 3) % 997;
                } elseif ($t2 === 1) {
                    $total = ($total * $a2 + $b2) % 1000003;
                    $energy = ($energy + $b2) % 1009;
                    $s2 = ($a2 * 13 + $b2) % 997;
                } elseif ($t2 === 2) {
                    if ($total < $a2) {
                        $total = $a2;
                    } elseif ($total > $b2) {
                        $total = $b2;
                    }
                    $count++;
                    $s2 = ($b2 - $a2 + 7) % 997;
                } elseif ($t2 === 3) {
                    $total = ($total + $a2 * 7 + $energy) % 1000003;
                    $energy = ($energy + $a2) % 1009;
                    $s2 = ($a2 * 19 + 5) % 997;
                } elseif ($t2 === 4) {
                    $total = ($total + $a2 * 3 + $b2 * 5) % 1000003;
                    $energy = ($energy + $a2 + $b2) % 1009;
                    $count++;
                    $s2 = ($a2 * 7 + $b2 * 11) % 997;
                } else {
                    if ($tblP[$idx]) {
                        $total = ($total + $a2 * 11) % 1000003;
                        $energy = ($energy + $a2) % 1009;
                        $s2 = ($a2 * 23 + 1) % 997;
                    } else {
                        $count++;
                        $s2 = 13;
                    }
                }

                $acc = ($acc + $s1 + $s2 * 3) % 1000003;
            }
            return ($acc + $total + $energy * 3 + $count * 7) % 1000003;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
