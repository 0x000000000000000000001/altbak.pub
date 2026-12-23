<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $samples = [];
        for ($i = 0; $i < $size; $i++) {
            $r = $i & 3;
            if ($r === 0) {
                $samples[] = (string)($i * 13 + 7);
            } elseif ($r === 1) {
                $samples[] = (string)(-($i * 7 + 3));
            } elseif ($r === 2) {
                $samples[] = 'notanint' . $i;
            } else {
                $samples[] = (string)($i * 5 + 11);
            }
        }
        return function ($count) use ($samples) {
            $acc = 0;
            for ($i = 0; $i < $count; $i++) {
                $s = $samples[$i];
                $len = \strlen($s);
                $j = 0;
                $neg = false;
                if ($len > 0 && $s[0] === '-') {
                    $neg = true;
                    $j = 1;
                }
                $ok = $j < $len;
                $val = 0;
                for (; $j < $len; $j++) {
                    $d = \ord($s[$j]) - 48;
                    if ($d < 0 || $d > 9) {
                        $ok = false;
                        break;
                    }
                    $val = $val * 10 + $d;
                }
                if ($ok) {
                    $signed = $neg ? -$val : $val;
                    if ($signed < -2147483648 || $signed > 2147483647) {
                        $acc += -1;
                    } else {
                        $acc += $signed;
                    }
                } else {
                    $acc += -1;
                }
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
