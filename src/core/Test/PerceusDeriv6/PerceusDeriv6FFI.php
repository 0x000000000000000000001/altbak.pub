<?php
// FP-style native PHP implementation; preparation is outside the timed action.

if (!\class_exists(M02FpExpr::class, false)) {
    final class M02FpExpr {
        public function __construct(
            public readonly int $tag,
            public readonly int $val,
            public readonly ?self $a,
            public readonly ?self $b
        ) {}
    }
}

$makeAction = function ($size) {
    return function () use ($size) {
        $mod = static function (int $a): int {
            $r = $a % 1000003;
            return $r < 0 ? $r + 1000003 : $r;
        };

        $pownGo = null;
        $pownGo = static function (int $a, int $k, int $acc) use (&$pownGo, $mod): int {
            if ($k <= 0) {
                return $acc;
            }
            return $pownGo($a, $k - 1, $mod($acc * $a));
        };

        $addE = null;
        $addE = static function (M02FpExpr $a, M02FpExpr $b) use (&$addE, $mod): M02FpExpr {
            if ($a->tag === 0 && $b->tag === 0) {
                return new M02FpExpr(0, $mod($a->val + $b->val), null, null);
            }
            if ($a->tag === 0 && $a->val === 0) {
                return $b;
            }
            if ($b->tag === 0 && $b->val === 0) {
                return $a;
            }
            if ($b->tag === 0) {
                return $addE($b, $a);
            }
            if ($a->tag === 0 && $b->tag === 2 && $b->a->tag === 0) {
                return $addE(new M02FpExpr(0, $mod($a->val + $b->a->val), null, null), $b->b);
            }
            if ($b->tag === 2 && $b->a->tag === 0) {
                return $addE($b->a, $addE($a, $b->b));
            }
            if ($a->tag === 2) {
                return $addE($a->a, $addE($a->b, $b));
            }
            return new M02FpExpr(2, 0, $a, $b);
        };

        $mulE = null;
        $mulE = static function (M02FpExpr $a, M02FpExpr $b) use (&$mulE, $mod): M02FpExpr {
            if ($a->tag === 0 && $b->tag === 0) {
                return new M02FpExpr(0, $mod($a->val * $b->val), null, null);
            }
            if (($a->tag === 0 && $a->val === 0) || ($b->tag === 0 && $b->val === 0)) {
                return new M02FpExpr(0, 0, null, null);
            }
            if ($a->tag === 0 && $a->val === 1) {
                return $b;
            }
            if ($b->tag === 0 && $b->val === 1) {
                return $a;
            }
            if ($b->tag === 0) {
                return $mulE($b, $a);
            }
            if ($a->tag === 0 && $b->tag === 3 && $b->a->tag === 0) {
                return $mulE(new M02FpExpr(0, $mod($a->val * $b->a->val), null, null), $b->b);
            }
            if ($b->tag === 3 && $b->a->tag === 0) {
                return $mulE($b->a, $mulE($a, $b->b));
            }
            if ($a->tag === 3) {
                return $mulE($a->a, $mulE($a->b, $b));
            }
            return new M02FpExpr(3, 0, $a, $b);
        };

        $powE = static function (M02FpExpr $a, M02FpExpr $b) use ($pownGo): M02FpExpr {
            if ($a->tag === 0 && $b->tag === 0) {
                return new M02FpExpr(0, $pownGo($a->val, $b->val, 1), null, null);
            }
            if ($b->tag === 0 && $b->val === 0) {
                return new M02FpExpr(0, 1, null, null);
            }
            if ($b->tag === 0 && $b->val === 1) {
                return $a;
            }
            if ($a->tag === 0 && $a->val === 0) {
                return new M02FpExpr(0, 0, null, null);
            }
            return new M02FpExpr(4, 0, $a, $b);
        };

        $lnE = static function (M02FpExpr $f): M02FpExpr {
            if ($f->tag === 0 && $f->val === 1) {
                return new M02FpExpr(0, 0, null, null);
            }
            return new M02FpExpr(5, 0, $f, null);
        };

        $deriv = null;
        $deriv = static function (int $x, M02FpExpr $e) use (&$deriv, $addE, $mulE, $powE, $lnE): M02FpExpr {
            switch ($e->tag) {
                case 0:
                    return new M02FpExpr(0, 0, null, null);
                case 1:
                    return new M02FpExpr(0, $x === $e->val ? 1 : 0, null, null);
                case 2:
                    return $addE($deriv($x, $e->a), $deriv($x, $e->b));
                case 3:
                    return $addE($mulE($e->a, $deriv($x, $e->b)), $mulE($e->b, $deriv($x, $e->a)));
                case 4:
                    return $mulE(
                        $powE($e->a, $e->b),
                        $addE(
                            $mulE($mulE($e->b, $deriv($x, $e->a)), $powE($e->a, new M02FpExpr(0, -1, null, null))),
                            $mulE($lnE($e->a), $deriv($x, $e->b))
                        )
                    );
                default:
                    return $mulE($deriv($x, $e->a), $powE($e->a, new M02FpExpr(0, -1, null, null)));
            }
        };

        $countNodes = null;
        $countNodes = static function (M02FpExpr $e) use (&$countNodes): int {
            if ($e->tag <= 1) {
                return 1;
            }
            if ($e->tag === 5) {
                return 1 + $countNodes($e->a);
            }
            return 1 + $countNodes($e->a) + $countNodes($e->b);
        };

        $nest = null;
        $nest = static function (int $i, M02FpExpr $e, int $acc) use (&$nest, $deriv, $countNodes, $mod): int {
            if ($i <= 0) {
                return $acc;
            }
            $eNext = $deriv(1, $e);
            $c = $countNodes($eNext);
            return $nest($i - 1, $eNext, $mod($acc * 31 + $c));
        };

        return function ($count) use ($nest) {
            $init = new M02FpExpr(
                4,
                0,
                new M02FpExpr(1, 1, null, null),
                new M02FpExpr(1, 1, null, null)
            );
            return $nest($count, $init, 0);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
