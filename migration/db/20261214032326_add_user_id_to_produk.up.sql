ALTER TABLE `produk`
ADD COLUMN `user_id` INT NULL AFTER `id`;

CREATE INDEX `idx_produk_user_id`
ON `produk` (`user_id`);

ALTER TABLE `produk`
ADD CONSTRAINT `fk_produk_user`
FOREIGN KEY (`user_id`) REFERENCES `user` (`id`);