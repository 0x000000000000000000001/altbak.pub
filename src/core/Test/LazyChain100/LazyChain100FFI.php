<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($_size) {
    return function () {
        $defer = function ($fn) {
            $done = false;
            $val = 0;
            return function () use (&$done, &$val, $fn) {
                if (!$done) {
                    $val = $fn();
                    $done = true;
                }
                return $val;
            };
        };
        $mapLazy = function ($f, $l) use ($defer) {
            return $defer(function () use ($f, $l) {
                return $f($l());
            });
        };
        $bindLazy = function ($l, $f) use ($defer) {
            return $defer(function () use ($l, $f) {
                $next = $f($l());
                return $next();
            });
        };
        $apLazy = function ($lf, $lx) use ($defer) {
            return $defer(function () use ($lf, $lx) {
                $fn = $lf();
                return $fn($lx());
            });
        };
        $buildChain = function ($k, $l) use (&$buildChain, $defer, $mapLazy, $bindLazy, $apLazy) {
            if ($k === 0) {
                return $l;
            }
            $mapped = $mapLazy(function ($x) use ($k) {
                return ($x + $k) % 1000003;
            }, $l);
            $bound = $bindLazy($mapped, function ($x) use ($defer) {
                return $defer(function () use ($x) {
                    return ($x * 2 + 1) % 1000003;
                });
            });
            $applied = $apLazy(
                $mapLazy(function ($a) {
                    return function ($b) use ($a) {
                        return ($a + $b) % 1000003;
                    };
                }, $bound),
                $defer(function () use ($k) {
                    return $k;
                })
            );
            return $buildChain($k - 1, $applied);
        };
        return function ($count) use ($defer, $buildChain) {
            $acc = 0;
            for ($r = 10; $r > 0; $r--) {
                $r0 = $r;
                $chain = $buildChain($count, $defer(function () use ($r0) {
                    return $r0;
                }));
                $acc += $chain();
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
