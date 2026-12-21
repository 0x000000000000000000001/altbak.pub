module Test.MtlTaglessAppM2000 (prepare) where

import Prelude

import Bench as Bench
import Bench.Mtl
  ( AccountState
  , Config
  , class MonadAccount
  , class MonadConfig
  , class MonadFail
  , catchFail
  , failWith
  , getConfig
  , getState
  , modifyState
  , putState
  )
import Control.Monad.Error.Class (catchError, throwError)
import Control.Monad.Except.Trans (ExceptT, runExceptT)
import Control.Monad.Reader.Trans (ReaderT(..), ask, runReaderT)
import Control.Monad.State.Trans (StateT(..), get, modify_, put, runStateT)
import Control.Monad.Trans.Class (lift)
import Data.Either (Either(..))
import Data.Identity (Identity)
import Data.Newtype (unwrap)
import Data.Tuple (Tuple(..))
import Effect (Effect)

-- Tagless Final / MTL polymorphic benchmark:
-- Business logic is polymorphic in `m` with MonadConfig / MonadAccount / MonadFail
-- constraints and runs over a newtype AppM wrapping ReaderT / StateT / ExceptT / Identity.

newtype AppM a = AppM (ReaderT Config (StateT AccountState (ExceptT Int Identity)) a)

derive newtype instance functorAppM :: Functor AppM
derive newtype instance applyAppM :: Apply AppM
derive newtype instance applicativeAppM :: Applicative AppM
derive newtype instance bindAppM :: Bind AppM
derive newtype instance monadAppM :: Monad AppM

instance monadConfigAppM :: MonadConfig AppM where
  getConfig = AppM ask

instance monadAccountAppM :: MonadAccount AppM where
  getState = AppM (lift get)
  putState s = AppM (lift (put s))
  modifyState f = AppM (lift (modify_ f))

instance monadFailAppM :: MonadFail AppM where
  failWith e = AppM (lift (lift (throwError e)))
  catchFail (AppM act) handler =
    AppM (ReaderT \cfg -> StateT \st ->
      catchError (runStateT (runReaderT act cfg) st) \err ->
        case handler err of
          AppM h -> runStateT (runReaderT h cfg) st)

runAppM :: forall a. Config -> AccountState -> AppM a -> Either Int (Tuple a AccountState)
runAppM cfg st (AppM act) = unwrap (runExceptT (runStateT (runReaderT act cfg) st))

applyBonus :: forall m. MonadConfig m => MonadAccount m => Int -> m Unit
applyBonus delta = do
  cfg <- getConfig
  st <- getState
  let bonus = mod (st.streak * cfg.mul + delta + cfg.bias) 97
  putState (st { balance = mod (st.balance + bonus) 1000003, streak = st.streak + 1 })

stepTx :: forall m. MonadConfig m => MonadAccount m => MonadFail m => Int -> m Unit
stepTx i = do
  cfg <- getConfig
  st <- getState
  let amount = mod (i * cfg.mul + cfg.bias + st.txCount * 7) 1009
  let fee = mod (amount + st.streak * 3) 41
  modifyState \s -> s
    { balance = mod (s.balance + amount) 1000003
    , feeAcc = mod (s.feeAcc + fee) 1000003
    , txCount = s.txCount + 1
    }
  if amount > cfg.limit && mod i 5 == 0 then
    failWith (mod (amount - cfg.limit) 251)
  else
    when (mod i 3 == 0) (applyBonus fee)

runLedger :: forall m. MonadConfig m => MonadAccount m => MonadFail m => Int -> Int -> m Int
runLedger i n
  | i >= n = do
      st <- getState
      pure (mod (st.balance + st.feeAcc * 3 + st.txCount * 7 + st.streak * 13) 1000003)
  | otherwise = do
      catchFail (stepTx i) \code ->
        modifyState \s -> s
          { feeAcc = mod (s.feeAcc + code + 1) 1000003
          , streak = 0
          }
      runLedger (i + 1) n

execute :: Int -> Config -> AccountState -> Int
execute n cfg initState = case runAppM cfg initState (runLedger 0 n) of
  Right (Tuple res _) -> res
  Left err -> err

prepare :: Effect (Effect Int)
prepare = do
  n0 <- Bench.opaque 2000
  cfg0 <- Bench.opaque { mul: 17, bias: 31, limit: 650 }
  st0 <- Bench.opaque { balance: 100, feeAcc: 0, txCount: 0, streak: 1 }
  pure do
    n <- Bench.opaque n0
    cfg <- Bench.opaque cfg0
    st <- Bench.opaque st0
    pure (execute n cfg st)
