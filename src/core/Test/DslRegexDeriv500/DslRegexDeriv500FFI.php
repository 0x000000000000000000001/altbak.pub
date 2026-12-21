<?php
// FP-style native PHP implementation; preparation is outside the timed action.

if (!\class_exists(M09FpRegex::class, false)) {
    final class M09FpRegex {
        public function __construct(
            public readonly int $tag,
            public readonly string $ch = '',
            public readonly ?self $a = null,
            public readonly ?self $b = null
        ) {}
    }
}

$makeAction = function ($size) {
    return function () use ($size) {
        // Tags: 0=Empty, 1=Eps, 2=Lit, 3=Alt, 4=Seq, 5=Star
        $eq = null;
        $eq = static function (M09FpRegex $x, M09FpRegex $y) use (&$eq): bool {
            if ($x->tag !== $y->tag) {
                return false;
            }
            if ($x->tag <= 1) {
                return true;
            }
            if ($x->tag === 2) {
                return $x->ch === $y->ch;
            }
            if ($x->tag === 5) {
                return $eq($x->a, $y->a);
            }
            return $eq($x->a, $y->a) && $eq($x->b, $y->b);
        };

        $nullable = null;
        $nullable = static function (M09FpRegex $r) use (&$nullable): bool {
            switch ($r->tag) {
                case 0:
                case 2:
                    return false;
                case 1:
                case 5:
                    return true;
                case 3:
                    return $nullable($r->a) || $nullable($r->b);
                default:
                    return $nullable($r->a) && $nullable($r->b);
            }
        };

        $mkAlt = static function (M09FpRegex $a, M09FpRegex $b) use ($eq): M09FpRegex {
            if ($a->tag === 0) {
                return $b;
            }
            if ($b->tag === 0) {
                return $a;
            }
            if ($eq($a, $b)) {
                return $a;
            }
            return new M09FpRegex(3, '', $a, $b);
        };

        $mkSeq = static function (M09FpRegex $a, M09FpRegex $b): M09FpRegex {
            if ($a->tag === 0 || $b->tag === 0) {
                return new M09FpRegex(0);
            }
            if ($a->tag === 1) {
                return $b;
            }
            if ($b->tag === 1) {
                return $a;
            }
            return new M09FpRegex(4, '', $a, $b);
        };

        $deriv = null;
        $deriv = static function (string $c, M09FpRegex $r) use (&$deriv, $mkAlt, $mkSeq, $nullable): M09FpRegex {
            switch ($r->tag) {
                case 0:
                case 1:
                    return new M09FpRegex(0);
                case 2:
                    return $r->ch === $c ? new M09FpRegex(1) : new M09FpRegex(0);
                case 3:
                    return $mkAlt($deriv($c, $r->a), $deriv($c, $r->b));
                case 4:
                    $da = $mkSeq($deriv($c, $r->a), $r->b);
                    if ($nullable($r->a)) {
                        return $mkAlt($da, $deriv($c, $r->b));
                    }
                    return $da;
                default:
                    return $mkSeq($deriv($c, $r->a), new M09FpRegex(5, '', $r->a));
            }
        };

        $matchesGo = null;
        $matchesGo = static function (M09FpRegex $r, string $s, int $i, int $n) use (&$matchesGo, $nullable, $deriv): bool {
            if ($r->tag === 0) {
                return false;
            }
            if ($i >= $n) {
                return $nullable($r);
            }
            return $matchesGo($deriv($s[$i], $r), $s, $i + 1, $n);
        };

        $ab = new M09FpRegex(
            5,
            '',
            new M09FpRegex(3, '', new M09FpRegex(2, 'a'), new M09FpRegex(2, 'b'))
        );
        $pat = new M09FpRegex(
            4,
            '',
            $ab,
            new M09FpRegex(
                4,
                '',
                new M09FpRegex(2, 'a'),
                new M09FpRegex(
                    4,
                    '',
                    new M09FpRegex(2, 'b'),
                    new M09FpRegex(4, '', new M09FpRegex(2, 'b'), $ab)
                )
            )
        );

        $bodies = ['aababbaaba', 'bbbaabaaab', 'abababbbaa', 'aaaaaaaaab', 'bababababb'];
        $samples = [];
        for ($i = 0; $i < $size; $i++) {
            $body = $bodies[$i % 5];
            $samples[] = ($i % 2 === 0) ? ($body . 'ab') : ('ba' . $body);
        }

        return function ($count) use ($pat, $samples, $size, $matchesGo) {
            $slice = $count === $size ? $samples : \array_slice($samples, 0, $count);
            return \array_reduce($slice, static function (int $acc, string $s) use ($pat, $matchesGo): int {
                $ok = $matchesGo($pat, $s, 0, \strlen($s));
                return ($acc * 3 + ($ok ? 1 : 0)) % 1000003;
            }, 0);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
