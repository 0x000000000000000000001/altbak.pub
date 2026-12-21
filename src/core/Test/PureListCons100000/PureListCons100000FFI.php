<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($_size) {
    return function () {
        $buildList = function ($count) {
            $acc = null;
            for ($n = $count; $n > 0; $n--) {
                $acc = (object) ['head' => ($n % 1000) + 1, 'tail' => $acc];
            }
            return $acc;
        };
        $foldList = function ($f, $init, $list) {
            $acc = $init;
            $idx = 0;
            while ($list !== null) {
                $acc = $f($idx)($acc)($list->head);
                $next = $list->tail;
                $list = $next;
                $idx++;
            }
            return $acc;
        };
        return function ($count) use ($buildList, $foldList) {
            return $foldList(
                function ($idx) {
                    return function ($total) use ($idx) {
                        return function ($x) use ($idx, $total) {
                            return $total + (1 + ($idx % 2)) * $x;
                        };
                    };
                },
                0,
                $buildList($count)
            );
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
