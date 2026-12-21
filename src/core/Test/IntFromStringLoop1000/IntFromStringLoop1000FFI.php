<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $samples = [];
        for ($i = 0; $i < $size; $i++) {
            switch ($i % 4) {
                case 0:
                    $samples[] = (string)($i * 13 + 7);
                    break;
                case 1:
                    $samples[] = (string)(-($i * 7 + 3));
                    break;
                case 2:
                    $samples[] = 'notanint' . $i;
                    break;
                default:
                    $samples[] = (string)($i * 5 + 11);
                    break;
            }
        }
        $parseStrictInt = function ($s) {
            if (\preg_match('/^-?\d+$/', $s) !== 1) {
                return null;
            }
            $f = (float)$s;
            if ($f < -2147483648.0 || $f > 2147483647.0) {
                return null;
            }
            return (int)$s;
        };
        return function ($count) use ($samples, $parseStrictInt) {
            $xs = $count === \count($samples) ? $samples : \array_slice($samples, 0, $count);
            return \array_reduce($xs, function ($acc, $s) use ($parseStrictInt) {
                $v = $parseStrictInt($s);
                return $acc + ($v === null ? -1 : $v);
            }, 0);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
