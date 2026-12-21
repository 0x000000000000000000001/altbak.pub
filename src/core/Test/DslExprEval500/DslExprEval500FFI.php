<?php
// FP-style native PHP implementation; preparation is outside the timed action.

if (!\class_exists(M08FpExpr::class, false)) {
    final class M08FpExpr {
        public function __construct(
            public readonly int $tag,
            public readonly int $num = 0,
            public readonly string $name = '',
            public readonly ?self $a = null,
            public readonly ?self $b = null,
            public readonly ?self $c = null
        ) {}
    }
    final class M08FpEnv {
        public function __construct(
            public readonly string $key,
            public readonly int $val,
            public readonly ?self $left = null,
            public readonly ?self $right = null
        ) {}
    }
}

$makeAction = function ($size) {
    return function () use ($size) {
        $mod = static function (int $a): int {
            $r = $a % 1000003;
            return $r < 0 ? $r + 1000003 : $r;
        };

        $envInsert = null;
        $envInsert = static function (string $k, int $v, ?M08FpEnv $m) use (&$envInsert): M08FpEnv {
            if ($m === null) {
                return new M08FpEnv($k, $v, null, null);
            }
            $cmp = \strcmp($k, $m->key);
            if ($cmp < 0) {
                return new M08FpEnv($m->key, $m->val, $envInsert($k, $v, $m->left), $m->right);
            }
            if ($cmp > 0) {
                return new M08FpEnv($m->key, $m->val, $m->left, $envInsert($k, $v, $m->right));
            }
            return new M08FpEnv($k, $v, $m->left, $m->right);
        };

        $envLookup = null;
        $envLookup = static function (string $k, ?M08FpEnv $m) use (&$envLookup): int {
            if ($m === null) {
                return 0;
            }
            $cmp = \strcmp($k, $m->key);
            if ($cmp < 0) {
                return $envLookup($k, $m->left);
            }
            if ($cmp > 0) {
                return $envLookup($k, $m->right);
            }
            return $m->val;
        };

        $isDigit = static function (string $c): bool {
            return $c >= '0' && $c <= '9';
        };

        $isAlpha = static function (string $c): bool {
            return $c >= 'a' && $c <= 'z';
        };

        $skipWs = null;
        $skipWs = static function (string $s, int $i, int $len) use (&$skipWs): int {
            if ($i < $len && $s[$i] === ' ') {
                return $skipWs($s, $i + 1, $len);
            }
            return $i;
        };

        $parseNum = null;
        $parseNum = static function (string $s, int $i, int $len, int $acc) use (&$parseNum, $isDigit): array {
            if ($i < $len && $isDigit($s[$i])) {
                return $parseNum($s, $i + 1, $len, $acc * 10 + (\ord($s[$i]) - 48));
            }
            return [$acc, $i];
        };

        $parseIdent = null;
        $parseIdent = static function (string $s, int $start, int $i, int $len) use (&$parseIdent, $isAlpha, $isDigit): array {
            if ($i < $len && ($isAlpha($s[$i]) || $isDigit($s[$i]))) {
                return $parseIdent($s, $start, $i + 1, $len);
            }
            return [\substr($s, $start, $i - $start), $i];
        };

        $parseExpr = null;

        $parseAtom = static function (string $s, int $i0, int $len) use (&$parseExpr, $skipWs, $isDigit, $isAlpha, $parseNum, $parseIdent): array {
            $i = $skipWs($s, $i0, $len);
            if ($i < $len) {
                $c = $s[$i];
                if ($c === '(') {
                    [$e, $i1] = $parseExpr($s, $i + 1, $len);
                    $i2 = $skipWs($s, $i1, $len);
                    return [$e, $i2 + 1];
                }
                if ($isDigit($c)) {
                    [$n, $i1] = $parseNum($s, $i, $len, 0);
                    return [new M08FpExpr(0, $n), $i1];
                }
                if ($isAlpha($c)) {
                    [$name, $i1] = $parseIdent($s, $i, $i, $len);
                    return [new M08FpExpr(1, 0, $name), $i1];
                }
            }
            return [new M08FpExpr(0, 0), $i];
        };

        $parseMulGo = null;
        $parseMulGo = static function (string $s, M08FpExpr $acc, int $i, int $len) use (&$parseMulGo, $skipWs, $parseAtom): array {
            $j = $skipWs($s, $i, $len);
            if ($j < $len && $s[$j] === '*') {
                [$rhs, $k] = $parseAtom($s, $j + 1, $len);
                return $parseMulGo($s, new M08FpExpr(4, 0, '', $acc, $rhs), $k, $len);
            }
            return [$acc, $j];
        };

        $parseMul = static function (string $s, int $i0, int $len) use ($parseAtom, $parseMulGo): array {
            [$lhs, $i1] = $parseAtom($s, $i0, $len);
            return $parseMulGo($s, $lhs, $i1, $len);
        };

        $parseAddGo = null;
        $parseAddGo = static function (string $s, M08FpExpr $acc, int $i, int $len) use (&$parseAddGo, $skipWs, $parseMul): array {
            $j = $skipWs($s, $i, $len);
            if ($j < $len) {
                if ($s[$j] === '+') {
                    [$rhs, $k] = $parseMul($s, $j + 1, $len);
                    return $parseAddGo($s, new M08FpExpr(2, 0, '', $acc, $rhs), $k, $len);
                }
                if ($s[$j] === '-') {
                    [$rhs, $k] = $parseMul($s, $j + 1, $len);
                    return $parseAddGo($s, new M08FpExpr(3, 0, '', $acc, $rhs), $k, $len);
                }
            }
            return [$acc, $j];
        };

        $parseAdd = static function (string $s, int $i0, int $len) use ($parseMul, $parseAddGo): array {
            [$lhs, $i1] = $parseMul($s, $i0, $len);
            return $parseAddGo($s, $lhs, $i1, $len);
        };

        $parseExpr = static function (string $s, int $i0, int $len) use (&$parseExpr, $skipWs, $parseIdent, $parseAdd): array {
            $i = $skipWs($s, $i0, $len);
            if ($i + 4 <= $len && \substr($s, $i, 4) === 'let ') {
                $start = $skipWs($s, $i + 4, $len);
                [$name, $i1] = $parseIdent($s, $start, $start, $len);
                $iEq = $skipWs($s, $i1, $len);
                [$rhs, $i2] = $parseExpr($s, $iEq + 1, $len);
                $iIn = $skipWs($s, $i2, $len);
                [$body, $i3] = $parseExpr($s, $iIn + 3, $len);
                return [new M08FpExpr(5, 0, $name, $rhs, $body), $i3];
            }
            if ($i + 3 <= $len && \substr($s, $i, 3) === 'if ') {
                [$cond, $i1] = $parseExpr($s, $i + 3, $len);
                $iQ = $skipWs($s, $i1, $len);
                [$tBr, $i2] = $parseExpr($s, $iQ + 1, $len);
                $iC = $skipWs($s, $i2, $len);
                [$fBr, $i3] = $parseExpr($s, $iC + 1, $len);
                return [new M08FpExpr(6, 0, '', $cond, $tBr, $fBr), $i3];
            }
            return $parseAdd($s, $i, $len);
        };

        $eval = null;
        $eval = static function (?M08FpEnv $env, M08FpExpr $e) use (&$eval, $envLookup, $envInsert, $mod): int {
            switch ($e->tag) {
                case 0:
                    return $e->num;
                case 1:
                    return $envLookup($e->name, $env);
                case 2:
                    return $mod($eval($env, $e->a) + $eval($env, $e->b));
                case 3:
                    return $mod($eval($env, $e->a) - $eval($env, $e->b) + 1000003);
                case 4:
                    return $mod($eval($env, $e->a) * $eval($env, $e->b));
                case 5:
                    $v = $eval($env, $e->a);
                    return $eval($envInsert($e->name, $v, $env), $e->b);
                default:
                    return $eval($env, $e->a) > 0 ? $eval($env, $e->b) : $eval($env, $e->c);
            }
        };

        $progs = [];
        for ($i = 0; $i < $size; $i++) {
            $a = (($i * 7 + 3) % 41) + 1;
            $b = (($i * 11 + 5) % 29) + 1;
            $c = (($i * 13 + 2) % 19) + 1;
            $progs[] = 'let x = ' . $a . ' * ' . $b . ' + ' . $c
                . ' in let y = x - ' . $b . ' * 3 in if y ? (x + y) * ' . $c . ' : x * 2 + ' . $a;
        }

        return function ($count) use ($progs, $size, $parseExpr, $eval, $mod) {
            $slice = $count === $size ? $progs : \array_slice($progs, 0, $count);
            return \array_reduce($slice, static function (int $acc, string $src) use ($parseExpr, $eval, $mod): int {
                [$expr] = $parseExpr($src, 0, \strlen($src));
                return $mod($acc * 31 + $eval(null, $expr));
            }, 0);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
