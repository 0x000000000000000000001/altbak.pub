<?php
// Imperative native PHP implementation; preparation is outside the timed action.

if (!\class_exists(M05ImpQSort::class, false)) {
    final class M05ImpQSort {
        public static function sort(array &$a, int $lo, int $hi): void {
            if ($lo >= $hi) {
                return;
            }
            $mid = ($lo + $hi) >> 1;
            $pivot = $a[$mid];
            $a[$mid] = $a[$hi];
            $a[$hi] = $pivot;
            $i = $lo;
            for ($j = $lo; $j < $hi; $j++) {
                $vj = $a[$j];
                if ($vj <= $pivot) {
                    $a[$j] = $a[$i];
                    $a[$i] = $vj;
                    $i++;
                }
            }
            $a[$hi] = $a[$i];
            $a[$i] = $pivot;
            self::sort($a, $lo, $i - 1);
            self::sort($a, $i + 1, $hi);
        }
    }
}

$makeAction = function ($size) {
    return function () use ($size) {
        $input = [];
        $seed = 12345;
        for ($i = 0; $i < $size; $i++) {
            $seed = ($seed * 11035 + 12345) % 65521;
            $input[$i] = $seed;
        }
        return function ($count) use ($input, $size) {
            $work = $count === $size ? $input : \array_slice($input, 0, $count);
            if ($count > 1) {
                M05ImpQSort::sort($work, 0, $count - 1);
            }
            $acc = 0;
            for ($i = 0; $i < $count; $i++) {
                $acc = ($acc * 31 + $work[$i] + $i) % 1000003;
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
