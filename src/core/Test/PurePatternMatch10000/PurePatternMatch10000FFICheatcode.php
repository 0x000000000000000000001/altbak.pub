<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $tags = [];
        $a = [];
        $b = [];
        $c = [];
        for ($i = 0; $i < $size; $i++) {
            $t = $i % 6;
            $tags[] = $t;
            if ($t === 0) {
                $a[] = $i % 97;
                $b[] = 0;
                $c[] = 0;
            } elseif ($t === 1) {
                $a[] = $i % 53;
                $b[] = 0;
                $c[] = 0;
            } elseif ($t === 2) {
                $a[] = $i % 41;
                $b[] = $i % 29;
                $c[] = 0;
            } elseif ($t === 3) {
                $a[] = $i % 83;
                $b[] = $i % 19;
                $c[] = 0;
            } elseif ($t === 4) {
                $a[] = $i % 17;
                $b[] = ($i % 13) + 1;
                $c[] = 0;
            } else {
                $a[] = $i % 3;
                $b[] = $i % 61;
                $c[] = $i % 37;
            }
        }
        return function ($count) use ($tags, $a, $b, $c) {
            $acc = 0;
            for ($i = 0; $i < $count; $i++) {
                switch ($tags[$i]) {
                    case 0:
                        $acc += $a[$i];
                        break;
                    case 1:
                        $acc -= $a[$i];
                        break;
                    case 2:
                        $acc += $a[$i] + $b[$i];
                        break;
                    case 3:
                        $acc += $a[$i] - $b[$i];
                        break;
                    case 4:
                        $acc += $a[$i] * $b[$i];
                        break;
                    default:
                        $acc += $a[$i] === 0 ? $b[$i] : $c[$i];
                        break;
                }
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
