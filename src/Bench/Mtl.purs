module Bench.Mtl
  ( Config
  , AccountState
  , class MonadConfig
  , getConfig
  , class MonadAccount
  , getState
  , putState
  , modifyState
  , class MonadFail
  , failWith
  , catchFail
  ) where

import Prelude

type Config =
  { mul :: Int
  , bias :: Int
  , limit :: Int
  }

type AccountState =
  { balance :: Int
  , feeAcc :: Int
  , txCount :: Int
  , streak :: Int
  }

class Monad m <= MonadConfig m where
  getConfig :: m Config

class Monad m <= MonadAccount m where
  getState :: m AccountState
  putState :: AccountState -> m Unit
  modifyState :: (AccountState -> AccountState) -> m Unit

class Monad m <= MonadFail m where
  failWith :: Int -> m Unit
  catchFail :: forall a. m a -> (Int -> m a) -> m a
