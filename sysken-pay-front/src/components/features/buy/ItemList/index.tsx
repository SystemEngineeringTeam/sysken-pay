import { MAX_QUANTITY, type CartItem, type Item } from "../../../../store/useCartStore";
import { PriceItemCard } from "../../../ui/PriceItemCard";
import styles from "./ItemList.module.scss";

type Props = {
  Items: CartItem[];
  /** 「−」を押したとき。数量を1つ減らす処理を渡す（1個のときは行が消える） */
  onDecrement: (itemId: number) => void;
  /** 「＋」を押したとき。数量を1つ増やす処理を渡す */
  onIncrement: (item: Item) => void;
  /** 上に出す見出し */
  title?: string;
  /** 見出しを青い帯にして目立たせる（次にやることを案内したいとき） */
  emphasis?: boolean;
  /** 見出しの隣に置く小さな画像（public 以下のパス） */
  icon?: string;
};

export const ItemList = ({ Items, onDecrement, onIncrement, title = "ご購入内容を確認してください", emphasis = false, icon }: Props) => {
  return (
    <div className={styles.container}>
      <div className={styles.heading}>
        <h2 className={`${styles.title} ${emphasis ? styles.emphasis : ""}`}>{title}</h2>
        {icon && <img src={icon} alt="" aria-hidden="true" className={styles.icon} />}
      </div>
      <div className={styles.list}>
        {Items.map(({ item, quantity }) => (
          <PriceItemCard
            key={item.item_id}
            title={item.item_name ?? ""}
            price={(item.price ?? 0) * quantity}
            quantity={quantity}
            onDecrement={() => onDecrement(item.item_id ?? 0)}
            onIncrement={() => onIncrement(item)}
            incrementDisabled={quantity >= MAX_QUANTITY}
          />
        ))}
      </div>
    </div>
  );
};
