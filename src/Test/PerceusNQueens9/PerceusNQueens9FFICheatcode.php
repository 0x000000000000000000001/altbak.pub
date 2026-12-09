<?php
// Imperative native PHP implementation; preparation is outside the timed action.

if (!\class_exists(M04ImpSolver::class, false)) {
    final class M04ImpSolver {
        public static function solve(int $n, int $row, array &$placed): int {
            if ($row === $n) {
                return 1;
            }
            $count = 0;
            for ($q = 1; $q <= $n; $q++) {
                $ok = true;
                for ($i = 0; $i < $row; $i++) {
                    $d = $row - $i;
                    $p = $placed[$i];
                    if ($p === $q || $p === $q + $d || $p === $q - $d) {
                        $ok = false;
                        break;
                    }
                }
                if ($ok) {
                    $placed[$row] = $q;
                    $count += self::solve($n, $row + 1, $placed);
                }
            }
            return $count;
        }
    }
}

$makeAction = function ($size) {
    return function () use ($size) {
        return function ($count) {
            $placed = \array_fill(0, $count > 0 ? $count : 1, 0);
            return M04ImpSolver::solve($count, 0, $placed);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
