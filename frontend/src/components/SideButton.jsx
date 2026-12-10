import clsx from "clsx";

const SideButton = ({ children, className, link, onClick, active = false, ...rest }) => {
  const button = (
    <button
      type="button"
      onClick={onClick}
      className={clsx(
        "px-8 py-2 transition-colors duration-300 ease-in-out border-1 rounded-3xl",
        active
          ? "bg-amber-200 text-black border-amber-200"
          : "text-[#E4C166] bg-transparent border-[#E4C166] hover:bg-amber-200 hover:text-black hover:border-amber-200",
        className
      )}
      {...rest}
    >
      {children}
    </button>
  );

  return link ? <a href={link}>{button}</a> : button;
};

export default SideButton;
