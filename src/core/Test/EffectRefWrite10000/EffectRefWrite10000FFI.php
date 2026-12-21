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
        $writeRef = function ($value, $ref) {
            $ref->value = $value;
        };
        // A reference belongs to one invocation, never to the prepared fixture.
        return function ($count) use ($newRef, $readRef, $writeRef) {
            $ref = $newRef(0);
            for ($i = 1; $i <= $count; $i++) {
                $writeRef($i, $ref);
            }
            return $readRef($ref);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
