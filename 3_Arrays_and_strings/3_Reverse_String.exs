defmodule MyString do
  def reverse_string(str), do: do_reverse_string(str, "")

  defp do_reverse_string(<<>>, acc), do: acc

  defp do_reverse_string(<<char::utf8, rest::binary>>, acc),
    do: do_reverse_string(rest, <<char::utf8, acc::binary>>)
end

ExUnit.start()

defmodule MyStringTest do
  use ExUnit.Case

  test "reverses ascii strings" do
    assert MyString.reverse_string("hello") == "olleh"
    assert MyString.reverse_string("Elixir") == "rixilE"
  end

  test "handles utf8 strings" do
    assert MyString.reverse_string("ü") == "ü"
    assert MyString.reverse_string("mañana") == "anañam"
    assert MyString.reverse_string("🙂👍") == "👍🙂"
  end
end
