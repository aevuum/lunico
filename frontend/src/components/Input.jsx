import clsx from "clsx";
import { forwardRef } from "react";

const Input = forwardRef(({ className, as, ...props }, ref) => {
  const Field = as ?? "input";
  return (
    <div>
      <Field
        ref={ref}
        {...props}
        className={clsx(
          "outline-none bg-transparent p-4 text-[#B69A52] placeholder:text-[#B69A52]/60 border-[#B69A52] border-1 focus:border-[#E4C166] transition-colors",
          className ?? "w-96 rounded-full"
        )}
      />
    </div>
  );
});

Input.displayName = "Input";

export default Input;
