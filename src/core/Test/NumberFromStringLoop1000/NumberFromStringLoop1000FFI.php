<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $samples = [];
        for ($i = 0; $i < $size; $i++) {
            switch ($i % 4) {
                case 0:
                    $samples[] = ($i % 97) . '.25';
                    break;
                case 1:
                    $samples[] = '-' . (($i % 53) + 1) . '.5';
                    break;
                case 2:
                    $samples[] = (($i % 9) + 1) . '.5e2';
                    break;
                default:
                    $samples[] = 'badnum' . $i;
                    break;
            }
        }
        $parseNum = function ($s) {
            if (!\is_numeric($s)) {
                return null;
            }
            $n = (float)$s;
            return \is_finite($n) ? $n : null;
        };
        return function ($count) use ($samples, $parseNum) {
            $xs = $count === \count($samples) ? $samples : \array_slice($samples, 0, $count);
            $total = \array_reduce($xs, function ($acc, $s) use ($parseNum) {
                $v = $parseNum($s);
                return $acc + ($v === null ? -1.0 : $v);
            }, 0.0);
            return (int)\floor($total * 100.0);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
