<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () {
        $newRef = function ($value) {
            return (object) ['value' => $value];
        };
        $readRef = function ($ref) {
            return $ref->value;
        };
        $modifyRef = function ($callback, $ref) {
            $ref->value = $callback($ref->value);
        };
        // A reference belongs to one invocation, never to the prepared fixture.
        return function ($count) use ($newRef, $readRef, $modifyRef) {
            $ref = $newRef(0);
            for ($i = 0; $i < $count; $i++) {
                $modifyRef(function ($value) {
                    return $value + 1;
                }, $ref);
            }
            return $readRef($ref);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
