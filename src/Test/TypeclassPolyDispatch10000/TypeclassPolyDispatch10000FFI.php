<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $polyStep = function ($ge, $add, $mul, $zero, $one, $toInt, $thr, $xs) {
            $reduced = \array_reduce($xs, function ($acc, $x) use ($ge, $add, $mul, $one, $thr) {
                return $ge($x, $thr) ? $add($acc, $x) : $add($mul($acc, $one), $x);
            }, $zero);
            return $toInt($reduced) % 1000003;
        };
        $ints = [];
        $nums = [];
        $pairs = [];
        for ($i = 0; $i < $size; $i++) {
            $ints[] = ($i * 13 + 5) % 97;
            $nums[] = (($i % 2) === 0 ? 1.5 : 0.5) + (($i % 5) === 0 ? 2.0 : 0.25);
            $pairs[] = (object)['x' => $i % 53, 'y' => ($i * 7) % 41];
        }
        return function ($count) use ($polyStep, $ints, $nums, $pairs) {
            $iSlice = $count === \count($ints) ? $ints : \array_slice($ints, 0, $count);
            $nSlice = $count === \count($nums) ? $nums : \array_slice($nums, 0, $count);
            $pSlice = $count === \count($pairs) ? $pairs : \array_slice($pairs, 0, $count);
            $geNum = function ($a, $b) { return $a >= $b; };
            $addNum = function ($a, $b) { return $a + $b; };
            $mulNum = function ($a, $b) { return $a * $b; };
            $idInt = function ($x) { return $x; };
            $floorInt = function ($x) { return (int)\floor($x); };
            $s1 = $polyStep($geNum, $addNum, $mulNum, 0, 1, $idInt, 40, $iSlice);
            $s2 = $polyStep($geNum, $addNum, $mulNum, 0.0, 1.0, $floorInt, 1.0, $nSlice);
            $s3 = $polyStep($geNum, $addNum, $mulNum, 0, 1, $idInt, 40, $iSlice);
            $s4 = $polyStep(
                function ($a, $b) {
                    return $a->x !== $b->x ? $a->x > $b->x : $a->y >= $b->y;
                },
                function ($a, $b) {
                    return (object)['x' => ($a->x + $b->x) % 1000003, 'y' => ($a->y + $b->y) % 1000003];
                },
                function ($a, $b) {
                    return (object)['x' => ($a->x * $b->x) % 1000003, 'y' => ($a->y * $b->y) % 1000003];
                },
                (object)['x' => 0, 'y' => 0],
                (object)['x' => 1, 'y' => 1],
                function ($p) {
                    return $p->x + $p->y;
                },
                (object)['x' => 20, 'y' => 10],
                $pSlice
            );
            return ($s1 + $s2 + $s3 + $s4) % 1000003;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
