<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($_size) {
    return function () {
        $stepApp = function ($env, $s, $i) {
            $cur = ($s * $env->mul + $env->bias + $i) & $env->mask;
            if ($i % 4 === 0) {
                $env->ref->v = ($env->ref->v + $cur) & $env->mask;
            }
            return $cur;
        };
        return function ($count) use ($stepApp) {
            $ref = (object)['v' => 7];
            $env = (object)['mul' => 1103515245, 'bias' => 12345, 'mask' => 1048575, 'ref' => $ref];
            $st = 1;
            for ($i = 0; $i < $count; $i++) {
                $st = $stepApp($env, $st, $i);
            }
            return ($st + $ref->v) & $env->mask;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
