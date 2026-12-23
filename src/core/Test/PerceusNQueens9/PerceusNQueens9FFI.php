<?php
// FP-style native PHP implementation; preparation is outside the timed action.

if (!\class_exists(M04FpIntList::class, false)) {
    final class M04FpIntList {
        public function __construct(
            public readonly int $head,
            public readonly ?self $tail
        ) {}
    }
    final class M04FpSolList {
        public function __construct(
            public readonly ?M04FpIntList $head,
            public readonly ?self $tail
        ) {}
    }
}

$makeAction = function ($size) {
    return function () use ($size) {
        $safe = null;
        $safe = static function (int $queen, int $diag, ?M04FpIntList $qs) use (&$safe): bool {
            if ($qs === null) {
                return true;
            }
            $q = $qs->head;
            return $queen !== $q
                && $queen !== $q + $diag
                && $queen !== $q - $diag
                && $safe($queen, $diag + 1, $qs->tail);
        };

        $appendSafe = null;
        $appendSafe = static function (int $k, ?M04FpIntList $soln, ?M04FpSolList $solns) use (&$appendSafe, $safe): ?M04FpSolList {
            if ($k <= 0) {
                return $solns;
            }
            if ($safe($k, 1, $soln)) {
                return $appendSafe(
                    $k - 1,
                    $soln,
                    new M04FpSolList(new M04FpIntList($k, $soln), $solns)
                );
            }
            return $appendSafe($k - 1, $soln, $solns);
        };

        $extend = null;
        $extend = static function (int $n, ?M04FpSolList $acc, ?M04FpSolList $solns) use (&$extend, $appendSafe): ?M04FpSolList {
            if ($solns === null) {
                return $acc;
            }
            return $extend($n, $appendSafe($n, $solns->head, $acc), $solns->tail);
        };

        $findSolutions = null;
        $findSolutions = static function (int $n, int $k) use (&$findSolutions, $extend): ?M04FpSolList {
            if ($k === 0) {
                return new M04FpSolList(null, null);
            }
            return $extend($n, null, $findSolutions($n, $k - 1));
        };

        $countList = null;
        $countList = static function (int $acc, ?M04FpSolList $xs) use (&$countList): int {
            if ($xs === null) {
                return $acc;
            }
            return $countList($acc + 1, $xs->tail);
        };

        return function ($count) use ($countList, $findSolutions) {
            return $countList(0, $findSolutions($count, $count));
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
