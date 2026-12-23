<?php
// FP-style native PHP implementation; preparation is outside the timed action.

if (!\class_exists(M01FpTree::class, false)) {
    final class M01FpTree {
        public function __construct(
            public readonly int $color,
            public readonly ?self $left,
            public readonly int $key,
            public readonly int $val,
            public readonly ?self $right
        ) {}
    }
    final class M01FpList {
        public function __construct(
            public readonly ?M01FpTree $head,
            public readonly ?self $tail
        ) {}
    }
}

$makeAction = function ($size) {
    return function () use ($size) {
        $isRed = static function (?M01FpTree $t): bool {
            return $t !== null && $t->color === 0;
        };

        $balance1 = static function (int $kv, int $vv, ?M01FpTree $t, ?M01FpTree $x): ?M01FpTree {
            if ($x === null) {
                return null;
            }
            if ($x->left !== null && $x->left->color === 0) {
                $ll = $x->left;
                return new M01FpTree(
                    0,
                    new M01FpTree(1, $ll->left, $ll->key, $ll->val, $ll->right),
                    $x->key,
                    $x->val,
                    new M01FpTree(1, $x->right, $kv, $vv, $t)
                );
            }
            if ($x->right !== null && $x->right->color === 0) {
                $lr = $x->right;
                return new M01FpTree(
                    0,
                    new M01FpTree(1, $x->left, $x->key, $x->val, $lr->left),
                    $lr->key,
                    $lr->val,
                    new M01FpTree(1, $lr->right, $kv, $vv, $t)
                );
            }
            return new M01FpTree(
                1,
                new M01FpTree(0, $x->left, $x->key, $x->val, $x->right),
                $kv,
                $vv,
                $t
            );
        };

        $balance2 = static function (?M01FpTree $t, int $kv, int $vv, ?M01FpTree $x): ?M01FpTree {
            if ($x === null) {
                return null;
            }
            if ($x->left !== null && $x->left->color === 0) {
                $rl = $x->left;
                return new M01FpTree(
                    0,
                    new M01FpTree(1, $t, $kv, $vv, $rl->left),
                    $rl->key,
                    $rl->val,
                    new M01FpTree(1, $rl->right, $x->key, $x->val, $x->right)
                );
            }
            if ($x->right !== null && $x->right->color === 0) {
                $rr = $x->right;
                return new M01FpTree(
                    0,
                    new M01FpTree(1, $t, $kv, $vv, $x->left),
                    $x->key,
                    $x->val,
                    new M01FpTree(1, $rr->left, $rr->key, $rr->val, $rr->right)
                );
            }
            return new M01FpTree(
                1,
                $t,
                $kv,
                $vv,
                new M01FpTree(0, $x->left, $x->key, $x->val, $x->right)
            );
        };

        $ins = null;
        $ins = static function (?M01FpTree $t, int $kx, int $vx) use (&$ins, $isRed, $balance1, $balance2): M01FpTree {
            if ($t === null) {
                return new M01FpTree(0, null, $kx, $vx, null);
            }
            if ($t->color === 0) {
                if ($kx < $t->key) {
                    return new M01FpTree(0, $ins($t->left, $kx, $vx), $t->key, $t->val, $t->right);
                }
                if ($t->key < $kx) {
                    return new M01FpTree(0, $t->left, $t->key, $t->val, $ins($t->right, $kx, $vx));
                }
                return new M01FpTree(0, $t->left, $kx, $vx, $t->right);
            }
            if ($kx < $t->key) {
                if ($isRed($t->left)) {
                    return $balance1($t->key, $t->val, $t->right, $ins($t->left, $kx, $vx));
                }
                return new M01FpTree(1, $ins($t->left, $kx, $vx), $t->key, $t->val, $t->right);
            }
            if ($t->key < $kx) {
                if ($isRed($t->right)) {
                    return $balance2($t->left, $t->key, $t->val, $ins($t->right, $kx, $vx));
                }
                return new M01FpTree(1, $t->left, $t->key, $t->val, $ins($t->right, $kx, $vx));
            }
            return new M01FpTree(1, $t->left, $kx, $vx, $t->right);
        };

        $setBlack = static function (?M01FpTree $t): ?M01FpTree {
            if ($t === null) {
                return null;
            }
            return new M01FpTree(1, $t->left, $t->key, $t->val, $t->right);
        };

        $insert = static function (?M01FpTree $t, int $k, int $v) use ($isRed, $setBlack, $ins): ?M01FpTree {
            if ($isRed($t)) {
                return $setBlack($ins($t, $k, $v));
            }
            return $ins($t, $k, $v);
        };

        $findVal = null;
        $findVal = static function (?M01FpTree $t, int $k) use (&$findVal): int {
            if ($t === null) {
                return 0;
            }
            if ($k < $t->key) {
                return $findVal($t->left, $k);
            }
            if ($t->key < $k) {
                return $findVal($t->right, $k);
            }
            return $t->val;
        };

        $lookupSum = null;
        $lookupSum = static function (?M01FpTree $t, int $i, int $stride, int $acc) use (&$lookupSum, $findVal): int {
            if ($i <= 0) {
                return $acc;
            }
            $v = $findVal($t, ($i * $stride) % 2000);
            return $lookupSum($t, $i - 1, $stride, ($acc + $v) % 1000003);
        };

        $buildCheckpoints = null;
        $buildCheckpoints = static function (int $i, int $n, ?M01FpTree $t, ?M01FpList $acc) use (&$buildCheckpoints, $insert): M01FpList {
            if ($i >= $n) {
                return new M01FpList($t, $acc);
            }
            $key = ($i * 37 + 13) % $n;
            $tNext = $insert($t, $key, ($i * 7 + 1) % 997);
            $accNext = ($i % 5 === 0) ? new M01FpList($tNext, $acc) : $acc;
            return $buildCheckpoints($i + 1, $n, $tNext, $accNext);
        };

        $foldl = null;
        $foldl = static function ($f, int $acc, ?M01FpList $xs) use (&$foldl): int {
            if ($xs === null) {
                return $acc;
            }
            return $foldl($f, $f($acc, $xs->head), $xs->tail);
        };

        return function ($count) use ($buildCheckpoints, $foldl, $lookupSum) {
            $snapshots = $buildCheckpoints(0, $count, null, null);
            return $foldl(static function (int $acc, ?M01FpTree $tr) use ($lookupSum): int {
                return ($acc * 3 + $lookupSum($tr, 12, 167, 0)) % 1000003;
            }, 0, $snapshots);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
