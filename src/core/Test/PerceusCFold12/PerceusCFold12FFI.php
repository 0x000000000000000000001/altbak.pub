<?php
// FP-style native PHP implementation; preparation is outside the timed action.

if (!\class_exists(M03FpExpr::class, false)) {
    final class M03FpExpr {
        public function __construct(
            public readonly int $tag,
            public readonly int $val,
            public readonly ?self $l,
            public readonly ?self $r
        ) {}
    }
}

$makeAction = function ($size) {
    return function () use ($size) {
        $mkExpr = null;
        $mkExpr = static function (int $n, int $v) use (&$mkExpr): M03FpExpr {
            if ($n === 0) {
                return $v === 0
                    ? new M03FpExpr(0, 1, null, null)
                    : new M03FpExpr(1, $v, null, null);
            }
            $vDown = $v > 1 ? $v - 1 : 0;
            return new M03FpExpr(2, 0, $mkExpr($n - 1, $v + 1), $mkExpr($n - 1, $vDown));
        };

        $appendAdd = null;
        $appendAdd = static function (M03FpExpr $e1, M03FpExpr $e2) use (&$appendAdd): M03FpExpr {
            if ($e1->tag === 2) {
                return new M03FpExpr(2, 0, $e1->l, $appendAdd($e1->r, $e2));
            }
            return new M03FpExpr(2, 0, $e1, $e2);
        };

        $appendMul = null;
        $appendMul = static function (M03FpExpr $e1, M03FpExpr $e2) use (&$appendMul): M03FpExpr {
            if ($e1->tag === 3) {
                return new M03FpExpr(3, 0, $e1->l, $appendMul($e1->r, $e2));
            }
            return new M03FpExpr(3, 0, $e1, $e2);
        };

        $reassoc = null;
        $reassoc = static function (M03FpExpr $e) use (&$reassoc, $appendAdd, $appendMul): M03FpExpr {
            if ($e->tag === 2) {
                return $appendAdd($reassoc($e->l), $reassoc($e->r));
            }
            if ($e->tag === 3) {
                return $appendMul($reassoc($e->l), $reassoc($e->r));
            }
            return $e;
        };

        $constFolding = null;
        $constFolding = static function (M03FpExpr $e) use (&$constFolding): M03FpExpr {
            if ($e->tag === 2) {
                $a = $constFolding($e->l);
                $b = $constFolding($e->r);
                if ($a->tag === 1 && $b->tag === 1) {
                    return new M03FpExpr(1, ($a->val + $b->val) % 1000003, null, null);
                }
                if ($a->tag === 1 && $b->tag === 2 && $b->r->tag === 1) {
                    return new M03FpExpr(2, 0, new M03FpExpr(1, ($a->val + $b->r->val) % 1000003, null, null), $b->l);
                }
                if ($a->tag === 1 && $b->tag === 2 && $b->l->tag === 1) {
                    return new M03FpExpr(2, 0, new M03FpExpr(1, ($a->val + $b->l->val) % 1000003, null, null), $b->r);
                }
                return new M03FpExpr(2, 0, $a, $b);
            }
            if ($e->tag === 3) {
                $a = $constFolding($e->l);
                $b = $constFolding($e->r);
                if ($a->tag === 1 && $b->tag === 1) {
                    return new M03FpExpr(1, ($a->val * $b->val) % 1000003, null, null);
                }
                if ($a->tag === 1 && $b->tag === 3 && $b->r->tag === 1) {
                    return new M03FpExpr(3, 0, new M03FpExpr(1, ($a->val * $b->r->val) % 1000003, null, null), $b->l);
                }
                if ($a->tag === 1 && $b->tag === 3 && $b->l->tag === 1) {
                    return new M03FpExpr(3, 0, new M03FpExpr(1, ($a->val * $b->l->val) % 1000003, null, null), $b->r);
                }
                return new M03FpExpr(3, 0, $a, $b);
            }
            return $e;
        };

        $eval = null;
        $eval = static function (M03FpExpr $e) use (&$eval): int {
            if ($e->tag === 0) {
                return 0;
            }
            if ($e->tag === 1) {
                return $e->val;
            }
            if ($e->tag === 2) {
                return ($eval($e->l) + $eval($e->r)) % 1000003;
            }
            return ($eval($e->l) * $eval($e->r)) % 1000003;
        };

        return function ($count) use ($mkExpr, $eval, $constFolding, $reassoc) {
            $e = $mkExpr($count, 1);
            $v1 = $eval($e);
            $v2 = $eval($constFolding($reassoc($e)));
            return ($v1 * 3 + $v2) % 1000003;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
