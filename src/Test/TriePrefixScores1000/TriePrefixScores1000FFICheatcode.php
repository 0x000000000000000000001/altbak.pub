<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $words = [];
        $lens = [];
        for ($i = 0; $i < $size; $i++) {
            $wlen = 4 + ($i % 5);
            $lens[$i] = $wlen;
            $w = [];
            for ($j = 0; $j < $wlen; $j++) {
                $w[$j] = ($i * ($j + 3) + $j * 5 + 1) % 8;
            }
            $words[$i] = $w;
        }
        return function ($count) use ($words, $lens) {
            $children = [];
            $counts = [];
            $nextNode = 1;
            for ($i = 0; $i < $count; $i++) {
                $node = 0;
                $w = $words[$i];
                $wlen = $lens[$i];
                for ($j = 0; $j < $wlen; $j++) {
                    $slot = ($node << 3) | $w[$j];
                    if (!isset($children[$slot])) {
                        $nxt = $nextNode++;
                        $children[$slot] = $nxt;
                        $counts[$nxt] = 1;
                    } else {
                        $nxt = $children[$slot];
                        $counts[$nxt]++;
                    }
                    $node = $nxt;
                }
            }
            $acc = 0;
            for ($i = 0; $i < $count; $i++) {
                $node = 0;
                $s = 0;
                $w = $words[$i];
                $wlen = $lens[$i];
                for ($j = 0; $j < $wlen; $j++) {
                    $slot = ($node << 3) | $w[$j];
                    if (!isset($children[$slot])) {
                        break;
                    }
                    $nxt = $children[$slot];
                    $s += $counts[$nxt];
                    $node = $nxt;
                }
                $acc = ($acc * 7 + $s) % 1000003;
            }
            return (($acc << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
