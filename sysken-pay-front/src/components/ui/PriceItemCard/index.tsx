import styles from "./PriceItemCard.module.scss";

type Props = {
  title: string;
  price: number;
  onDelete?: () => void;
  /** 数量ステッパー（− 3 ＋）。quantity と onDecrement / onIncrement をそろえて渡すと、削除ボタンの代わりに出る */
  quantity?: number;
  onDecrement?: () => void;
  onIncrement?: () => void;
  /** 「＋」を押せなくする（数量が上限のとき） */
  incrementDisabled?: boolean;
};

export const PriceItemCard = ({ title, price, onDelete, quantity, onDecrement, onIncrement, incrementDisabled }: Props) => {
  const showStepper = quantity !== undefined && onDecrement && onIncrement;

  return (
    <div className={styles.wrapper}>
      <div className={styles.card}>
        <div className={styles.content}>
          <span className={styles.title}>{title}</span>
          <span className={styles.priceContainer}>
            <span className={styles.currency}>¥</span>
            <span className={styles.price}>{price.toLocaleString()}</span>
          </span>
        </div>
      </div>

      {showStepper ? (
        <div className={styles.stepper}>
          <button
            className={styles.stepButton}
            onClick={onDecrement}
            type="button"
            aria-label={quantity <= 1 ? "削除" : "1個減らす"}
          >
            −
          </button>
          <span className={styles.quantity} aria-live="polite">
            {quantity}
          </span>
          <button
            className={styles.stepButton}
            onClick={onIncrement}
            type="button"
            aria-label="1個増やす"
            disabled={incrementDisabled}
          >
            ＋
          </button>
        </div>
      ) : (
        onDelete && (
          <button className={styles.deleteButton} onClick={onDelete} type="button">
            削除<span className={styles.closeIcon}>✕</span>
          </button>
        )
      )}
    </div>
  );
};
