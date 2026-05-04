class LogLineParser
  def initialize(line)
    @line = line
  end

  def message
    col_idx = @line.index(':')
    val = @line.slice(col_idx + 1, @line.size)
    return val.strip
  end

  def log_level
    start_index = @line.index('[')
    end_index = @line.index(']')
    return @line.slice(start_index + 1, end_index - 1).downcase
  end

  def reformat
    return "#{message} (#{log_level})"
  end
end
