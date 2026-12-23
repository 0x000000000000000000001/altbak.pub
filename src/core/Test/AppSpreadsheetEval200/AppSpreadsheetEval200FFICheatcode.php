<?php
// Imperative native PHP implementation; preparation is outside the timed action.

if (!\class_exists(M40Imp_Eval::class, false)) {
    final class M40Imp_Eval {
        public static function evalCell(int $idx, array &$vals, array &$done): int {
            if ($done[$idx]) {
                return $vals[$idx];
            }
            if ($idx < 20) {
                $v = 3 + (($idx * 11 + 5) % 47);
            } else {
                $m = $idx % 5;
                if ($m === 0) {
                    $a = self::evalCell($idx - 1, $vals, $done);
                    $b = (self::evalCell($idx - 7, $vals, $done) * 3) % 1000003;
                    $v = ($a + $b) % 1000003;
                } elseif ($m === 1) {
                    $lo = $idx > 8 ? $idx - 8 : 0;
                    $s = 0;
                    for ($k = $lo; $k < $idx; $k++) {
                        $s = ($s + self::evalCell($k, $vals, $done)) % 1000003;
                    }
                    $v = $s;
                } elseif ($m === 2) {
                    $c = self::evalCell($idx - 3, $vals, $done);
                    if (($c & 1) === 0) {
                        $v = (self::evalCell($idx - 2, $vals, $done) + 11) % 1000003;
                    } else {
                        $v = (self::evalCell($idx - 5, $vals, $done) * 2) % 1000003;
                    }
                } elseif ($m === 3) {
                    $a = self::evalCell(($idx * 3) % $idx, $vals, $done);
                    $b = (self::evalCell($idx - 1, $vals, $done) + 1) % 1000003;
                    $v = ($a * $b) % 1000003;
                } else {
                    $lo = $idx > 5 ? $idx - 5 : 0;
                    $s = 0;
                    for ($k = $lo; $k < $idx; $k++) {
                        $s = ($s + self::evalCell($k, $vals, $done)) % 1000003;
                    }
                    $v = ($s + self::evalCell($idx - 9, $vals, $done)) % 1000003;
                }
            }
            $vals[$idx] = $v;
            $done[$idx] = true;
            return $v;
        }
    }
}

$makeAction = function ($_size) {
    return function () {
        return function ($count) {
            $vals = \array_fill(0, $count, 0);
            $done = \array_fill(0, $count, false);
            $acc = 0;
            for ($i = 0; $i < $count; $i++) {
                $acc = ($acc * 7 + M40Imp_Eval::evalCell($i, $vals, $done)) % 1000003;
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
